import { Trash } from 'lucide-react'
import { lazy, Suspense, useEffect, useRef, useState, type MouseEvent } from 'react'
import type { ImageRecord } from '../shared/api.ts'
import { bandCount } from '../shared/bandCount.ts'
import FailureNotice from '../shared/FailureNotice.tsx'
import IconButton from '../shared/IconButton.tsx'
import { LOAD_FAILED_TEXT, NO_IMAGES_TEXT, REMOVE_FAILED_TEXT } from '../shared/imageText.ts'
import LoadBoundary from '../shared/LoadBoundary.tsx'
import { useImages } from '../shared/useImages.ts'
import UploadForm from './UploadForm.tsx'

const loadDialog = () => import('../image/ImageDialog.tsx')
const ImageDialog = lazy(loadDialog)

const detail = 'm-0 text-[0.875rem] text-muted tabular-nums' // the lines under the name on a card

export default function ListPage() {
  // Also for the viewer, so that its upload goes on when it closes.
  const all = useImages()
  const {
    images,
    loaded,
    loadFailed,
    maxFileBytes,
    upload,
    uploadMessage,
    startUpload,
    setUploadMessage,
    removeFailed,
    remove,
    failures,
    dismissFailure,
    dismissFailures,
  } = all
  const [opened, setOpened] = useState<ImageRecord | null>(null)
  const title = useRef<HTMLHeadingElement>(null)

  // Gets the code of the dialog early, so that the first click does not wait.
  // If this fails, the first click tries again.
  useEffect(() => {
    if (loaded) loadDialog().catch(() => {})
  }, [loaded])

  // The form says why an upload failed. So without the viewer, it counts as seen.
  // After every render, because a failure can arrive at any time.
  useEffect(() => {
    if (!opened && failures.some((failure) => failure.kind === 'upload')) dismissFailures('upload')
  })

  // For the page without a viewer. The viewer has its own notice.
  const notice = (
    <FailureNotice
      failures={failures.filter((failure) => failure.kind === 'download')}
      onClose={dismissFailure}
    />
  )

  // With these keys, the browser opens the image's own address in a new tab,
  // a new window or as a download.
  function open(event: MouseEvent, image: ImageRecord) {
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    setOpened(image)
  }

  // The browser gives the focus back to the card. An image that was deleted in
  // the viewer has none, and the focus would be lost.
  function close() {
    if (!images.some((image) => image.id === opened?.id)) title.current!.focus({ preventScroll: true })
    setOpened(null)
  }

  return (
    <main>
      <h1 ref={title} tabIndex={-1}>
        GeoTIFF Viewer
      </h1>
      <UploadForm
        maxFileBytes={maxFileBytes}
        upload={upload}
        uploadMessage={uploadMessage}
        startUpload={startUpload}
        setUploadMessage={setUploadMessage}
      />
      {loadFailed && (
        <p className="message" role="alert">
          {LOAD_FAILED_TEXT}
        </p>
      )}
      {removeFailed && (
        <p className="message" role="alert">
          {REMOVE_FAILED_TEXT}
        </p>
      )}
      {!opened && notice}
      {/* Without its own boundary, a failure here would remove the list and a
          running upload. The message is above the cards, where it is seen. */}
      {opened && (
        <LoadBoundary
          key={opened.id}
          fallback={
            <>
              <p className="message" role="alert">
                The image could not be opened. Reload the page to try again.
              </p>
              {notice}
            </>
          }
        >
          <Suspense fallback={null}>
            <ImageDialog image={opened} images={all} onClose={close} />
          </Suspense>
        </LoadBoundary>
      )}
      {loaded && images.length === 0 && <p className="m-0 rounded-xl border border-line px-4 py-16 text-center text-muted">{NO_IMAGES_TEXT}</p>}
      <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(15rem,100%),1fr))] gap-5">
        {images.map((image) => (
          <li
            key={image.id}
            className="flex flex-col rounded-xl border border-line bg-surface [transition:border-color_0.2s] hover:border-line-strong"
          >
            <a
              className="rounded-t-xl"
              href={`/images/${image.id}`}
              aria-haspopup="dialog"
              onClick={(event) => open(event, image)}
            >
              <img
                className="block aspect-4/3 w-full rounded-t-[calc(var(--radius-xl)-1px)] bg-canvas object-contain"
                src={`/api/images/${image.id}/thumbnail`}
                alt={image.original_name}
              />
            </a>
            <div className="flex flex-1 flex-col px-4 pt-3.5 pb-4">
              <h2 className="mb-1 leading-snug font-semibold wrap-anywhere">{image.original_name}</h2>
              <p className={detail}>
                <time dateTime={image.uploaded_at}>{new Date(image.uploaded_at).toLocaleString()}</time>
              </p>
              <div className="mt-auto flex flex-wrap items-end justify-between gap-2 pt-2">
                <div>
                  <p className={detail}>
                    {image.width} × {image.height} pixels
                  </p>
                  <p className={detail}>{bandCount(image.band_count)}</p>
                </div>
                <IconButton
                  className="min-w-10 bg-transparent text-muted hover:border-danger hover:text-danger pointer-coarse:min-w-11"
                  aria-label={`Delete ${image.original_name}`}
                  tooltip="Delete"
                  onClick={() => remove(image)}
                >
                  <Trash size={18} />
                </IconButton>
              </div>
            </div>
          </li>
        ))}
      </ul>
    </main>
  )
}
