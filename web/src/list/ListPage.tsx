import { lazy, Suspense, useEffect, useState, type MouseEvent } from 'react'
import { ApiError, deleteImage, getConfig, listImages, type ImageRecord } from '../shared/api.ts'
import { bandCount } from '../shared/bandCount.ts'
import LoadBoundary from '../shared/LoadBoundary.tsx'
import UploadForm from './UploadForm.tsx'

const loadDialog = () => import('../image/ImageDialog.tsx')
const ImageDialog = lazy(loadDialog)

export default function ListPage() {
  const [images, setImages] = useState<ImageRecord[]>([])
  const [loaded, setLoaded] = useState(false)
  const [loadFailed, setLoadFailed] = useState(false)
  const [removeFailed, setRemoveFailed] = useState(false)
  const [opened, setOpened] = useState<ImageRecord | null>(null)
  const [maxFileBytes, setMaxFileBytes] = useState<number | null>(null)

  useEffect(() => {
    listImages().then(
      (list) => {
        // An upload can finish before the list arrives. Keep its image first.
        setImages((added) => [...added.filter((a) => !list.some((i) => i.id === a.id)), ...list])
        setLoaded(true)
        // Gets the code of the dialog early, so that the first click does not
        // wait. If this fails, the first click tries again.
        loadDialog().catch(() => {})
      },
      () => setLoadFailed(true),
    )
  }, [])

  // The largest file that the server accepts. Without an answer, the form shows
  // no limit, and the server still refuses a larger file.
  useEffect(() => {
    const controller = new AbortController()
    getConfig(controller.signal).then(
      (config) => {
        if (config.max_file_bytes > 0) setMaxFileBytes(config.max_file_bytes)
      },
      () => {},
    )
    return () => controller.abort()
  }, [])

  // With these keys, the browser opens the image's own address in a new tab,
  // a new window or as a download.
  function open(event: MouseEvent, image: ImageRecord) {
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    event.preventDefault()
    setOpened(image)
  }

  async function remove(id: string) {
    if (!window.confirm('Remove this image from the list? The file stays on the server.')) return
    setRemoveFailed(false)
    try {
      await deleteImage(id)
    } catch (error) {
      // 404 means that the image is already hidden.
      if (!(error instanceof ApiError && error.status === 404)) {
        setRemoveFailed(true)
        return
      }
    }
    setImages((current) => current.filter((i) => i.id !== id))
  }

  return (
    <main>
      <h1>GeoTIFF Viewer</h1>
      <UploadForm
        maxFileBytes={maxFileBytes}
        // The list can arrive during the upload and already have the image.
        onUploaded={(image) =>
          setImages((current) => [image, ...current.filter((i) => i.id !== image.id)])
        }
      />
      {loadFailed && (
        <p className="message" role="alert">
          The images could not be loaded. Is the server running?
        </p>
      )}
      {removeFailed && (
        <p className="message" role="alert">
          The image could not be removed. Please try again.
        </p>
      )}
      {/* Without its own boundary, a failure here would remove the list and a
          running upload. The message is above the cards, where it is seen. */}
      {opened && (
        <LoadBoundary
          key={opened.id}
          fallback={
            <p className="message" role="alert">
              The image could not be opened. Reload the page to try again.
            </p>
          }
        >
          <Suspense fallback={null}>
            <ImageDialog image={opened} onClose={() => setOpened(null)} />
          </Suspense>
        </LoadBoundary>
      )}
      {loaded && images.length === 0 && <p className="empty">No images yet. Upload a GeoTIFF to start.</p>}
      <ul className="cards">
        {images.map((image) => (
          <li key={image.id} className="card">
            <a href={`/images/${image.id}`} aria-haspopup="dialog" onClick={(event) => open(event, image)}>
              <img src={`/api/images/${image.id}/thumbnail`} alt={image.original_name} />
            </a>
            <div className="card-body">
              <h2>{image.original_name}</h2>
              <p>
                <time dateTime={image.uploaded_at}>{new Date(image.uploaded_at).toLocaleString()}</time>
              </p>
              <div className="card-foot">
                <div>
                  <p>
                    {image.width} × {image.height} pixels
                  </p>
                  <p>{bandCount(image.band_count)}</p>
                </div>
                <button type="button" aria-label={`Delete ${image.original_name}`} onClick={() => remove(image.id)}>
                  Delete
                </button>
              </div>
            </div>
          </li>
        ))}
      </ul>
    </main>
  )
}
