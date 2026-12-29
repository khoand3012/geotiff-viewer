import { useRef, useState, type ChangeEvent } from 'react'
import type { ImageRecord } from '../../shared/api.ts'
import { LOAD_FAILED_TEXT, NO_IMAGES_TEXT, REMOVE_FAILED_TEXT } from '../../shared/imageText.ts'
import { saveImage } from '../../shared/saveImage.ts'
import UploadProgress from '../../shared/UploadProgress.tsx'
import { fileHint } from '../../shared/uploadRules.ts'
import type { Images } from '../../shared/useImages.ts'

export interface Props {
  images: Images
  onOpen(image: ImageRecord): void // add as a layer, or zoom to it
  onFiles(files: File[]): void // from the upload button
  onRemoved(image: ImageRecord): void
}

// Called only when the element appears, not in each render.
const scrollTo = (element: HTMLElement | null) => element?.scrollIntoView({ block: 'nearest' })

export default function ImagesTab({ images: list, onOpen, onFiles, onRemoved }: Props) {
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
    <div className="px-3 pb-3">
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
            onOpen={() => onOpen(image)}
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
  onOpen(): void
  onDelete(): void
}

const rowButton = 'bg-transparent px-3 text-[0.875rem] text-muted'

// Each row holds its own download: two can run at the same time.
function Row({ image, onOpen, onDelete }: RowProps) {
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
      <button
        type="button"
        className="flex w-full items-center gap-3 border-transparent bg-transparent p-0 text-left"
        onClick={onOpen}
      >
        {/* A dragged picture counts as a file: a drop would upload it. */}
        <img
          className="aspect-4/3 w-16 flex-none rounded bg-canvas object-contain"
          src={`/api/images/${id}/thumbnail`}
          alt=""
          draggable={false}
        />
        <span className="min-w-0 text-[0.875rem] wrap-anywhere" title={name}>
          {name}
        </span>
      </button>
      <div className="mt-1 flex justify-end gap-2">
        <button
          type="button"
          className={rowButton}
          aria-label={`Download ${name}`}
          disabled={saving}
          onClick={download}
        >
          {saving ? 'Saving…' : 'Download'}
        </button>
        <button
          type="button"
          className={`${rowButton} hover:border-danger hover:text-danger`}
          aria-label={`Delete ${name}`}
          onClick={onDelete}
        >
          Delete
        </button>
      </div>
      {failed && (
        <p className="message my-1 text-[0.875rem]" role="alert">
          {name} could not be downloaded. Please try again.
        </p>
      )}
    </li>
  )
}
