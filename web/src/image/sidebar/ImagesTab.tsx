import { Download, LayersPlus, LoaderCircle, Trash } from 'lucide-react'
import { useRef, useState, type ChangeEvent } from 'react'
import type { ImageRecord } from '../../shared/api.ts'
import IconButton from '../../shared/IconButton.tsx'
import { LOAD_FAILED_TEXT, NO_IMAGES_TEXT, REMOVE_FAILED_TEXT } from '../../shared/imageText.ts'
import { saveImage } from '../../shared/saveImage.ts'
import UploadProgress from '../../shared/UploadProgress.tsx'
import { fileHint } from '../../shared/uploadRules.ts'
import type { Images } from '../../shared/useImages.ts'

export interface Props {
  images: Images
  onAdd(image: ImageRecord): void // add as a layer, or zoom to it
  onFiles(files: File[]): void // from the upload button
  onRemoved(image: ImageRecord): void
}

// Called only when the element appears, not in each render.
const scrollTo = (element: HTMLElement | null) => element?.scrollIntoView({ block: 'nearest' })

export default function ImagesTab({ images: list, onAdd, onFiles, onRemoved }: Props) {
  const { images, loaded, loadFailed, maxFileBytes, upload, uploadMessage, removeFailed, remove } =
    list
  const input = useRef<HTMLInputElement>(null)

  function choose(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? [])
    // Empty again: the same file can then be chosen once more, after a failure.
    event.target.value = ''
    if (files.length > 0) onFiles(files)
  }

  return (
    <div className="p-3">
      <button
        type="button"
        className="w-full enabled:border-transparent enabled:bg-accent enabled:font-semibold
          enabled:text-on-accent enabled:hover:bg-accent-hover"
        disabled={upload !== null}
        onClick={() => input.current!.click()}
      >
        Upload a GeoTIFF
      </button>
      <input ref={input} type="file" accept=".tif,.tiff" hidden onChange={choose} />
      <p className="mt-1 mb-0 text-[0.75rem] text-muted">{fileHint(maxFileBytes)}</p>
      {uploadMessage && (
        <p className="message" role="alert">
          {uploadMessage}
        </p>
      )}
      {upload && (
        <>
          <p className="mt-3 mb-0 text-[0.875rem] wrap-anywhere">{upload.file.name}</p>
          <UploadProgress sent={upload.sent} size={upload.file.size} />
        </>
      )}
      {loadFailed && (
        <p className="message" role="alert">
          {LOAD_FAILED_TEXT}
        </p>
      )}
      {removeFailed && (
        // The user can be far down in the list.
        <p ref={scrollTo} className="message" role="alert">
          {REMOVE_FAILED_TEXT}
        </p>
      )}
      {loaded && images.length === 0 && (
        <p className="text-[0.875rem] text-muted">{NO_IMAGES_TEXT}</p>
      )}
      <ul className="mt-3 mb-0 list-none p-0">
        {images.map((image) => (
          <Row
            key={image.id}
            image={image}
            onAdd={() => onAdd(image)}
            onDelete={async () => {
              if (await remove(image)) onRemoved(image)
            }}
          />
        ))}
      </ul>
    </div>
  )
}

interface RowProps {
  image: ImageRecord
  onAdd(): void
  onDelete(): void
}

const rowButton =
  'min-w-10 border-transparent bg-transparent text-muted pointer-coarse:min-w-11'

// Each row holds its own download: two can run at the same time.
function Row({ image, onAdd, onDelete }: RowProps) {
  const { id, original_name: name } = image
  const [saving, setSaving] = useState(false)
  const [failed, setFailed] = useState(false)

  async function download() {
    setSaving(true)
    setFailed(false)
    // Nothing is awaited before this: the browser allows the "Save as" window
    // only for some seconds after the click.
    const result = await saveImage(image)
    setSaving(false)
    setFailed(result === 'failed')
  }

  return (
    <li className="border-b border-b-line py-2">
      <div className="flex items-center gap-3">
        {/* A dragged picture counts as a file: a drop would upload it. */}
        <img
          className="aspect-4/3 w-16 flex-none rounded bg-canvas object-contain"
          src={`/api/images/${id}/thumbnail`}
          alt=""
          draggable={false}
        />
        <div className="min-w-0 flex-1">
          <p className="m-0 text-[0.875rem] leading-snug font-medium wrap-anywhere">{name}</p>
          <div className="flex justify-end">
            <IconButton
              className={rowButton}
              aria-label={`Add ${name} to the layers`}
              tooltip="Add to the layers"
              onClick={onAdd}
            >
              <LayersPlus size={18} />
            </IconButton>
            <IconButton
              className={rowButton}
              aria-label={`Download ${name}`}
              aria-busy={saving}
              tooltip={saving ? 'Saving…' : 'Download'}
              disabled={saving}
              onClick={download}
            >
              {saving ? (
                <LoaderCircle size={18} className="motion-safe:animate-spin" />
              ) : (
                <Download size={18} />
              )}
            </IconButton>
            <IconButton
              className={`${rowButton} hover:border-danger hover:text-danger`}
              aria-label={`Delete ${name}`}
              tooltip="Delete"
              onClick={onDelete}
            >
              <Trash size={18} />
            </IconButton>
          </div>
        </div>
      </div>
      {failed && (
        <p className="message my-1 text-[0.875rem]" role="alert">
          {name} could not be downloaded. Please try again.
        </p>
      )}
    </li>
  )
}
