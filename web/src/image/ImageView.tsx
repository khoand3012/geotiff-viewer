import { lazy, Suspense, useEffect, useMemo, useState, type ReactNode } from 'react'
import { ApiError, getPlacement, type ImageRecord, type NotPlacedReason, type Placement } from '../shared/api.ts'
import { bandCount } from '../shared/bandCount.ts'
import LoadBoundary from '../shared/LoadBoundary.tsx'
import PictureViewer from './picture/PictureViewer.tsx'

// The map and OpenLayers are loaded only when an image is placed.
const MapView = lazy(() => import('./map/MapView.tsx'))

// Why an image is not on the map.
const BADGES: Record<NotPlacedReason, string> = {
  no_crs: 'No CRS detected',
  no_position: 'No position in the file',
  local_crs: 'Local coordinate system',
  not_convertible: 'CRS not supported',
  outside_map: 'Outside the map area',
  crosses_180: 'Crosses the 180° line',
}

// "4 bands (blue, unnamed, red, nir)". A file without names gives an empty list.
function bandText({ band_count, band_names }: ImageRecord): string {
  const count = bandCount(band_count)
  if (band_names.length === 0) return count
  return `${count} (${band_names.map((name) => name || 'unnamed').join(', ')})`
}

const centred = 'absolute inset-0 m-0 grid place-content-center' // a text in the empty frame
const note = 'note m-0 rounded-[999px] border border-current px-2.5 py-0.5 text-[0.8125rem] text-warning'
const label = 'text-[0.75rem] text-muted' // of one detail
const value = 'wrap-anywhere tabular-nums'

// In the place of the picture, until it or the map can be shown.
const waiting = (
  <div className="picture">
    <p className={centred}>Loading…</p>
  </div>
)

const removed = (
  <div className="picture">
    <p className={centred} role="alert">
      Image not found
    </p>
  </div>
)

// The picture without a map, below a message that says why there is no map.
function PlainPicture({ image, message }: { image: ImageRecord; message: string }) {
  return (
    <>
      <p className="message m-0 px-5 py-2" role="alert">
        {message}
      </p>
      <PictureViewer image={image} />
    </>
  )
}

interface Props {
  image: ImageRecord
  children?: ReactNode
}

// The details and the picture. The parent gives the height. Children, such as
// a close button, go at the end of the details.
export default function ImageView(props: Props) {
  // The key removes the answer, the map and the messages of the image before.
  return <OneImage key={props.image.id} {...props} />
}

function OneImage({ image, children }: Props) {
  // null until the answer is here.
  const [placement, setPlacement] = useState<Placement | 'failed' | 'not found' | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    getPlacement(image.id, controller.signal).then(
      (answer) => {
        if (!controller.signal.aborted) setPlacement(answer)
      },
      (error) => {
        if (controller.signal.aborted) return
        // 404 means that someone has removed the image from the list.
        setPlacement(error instanceof ApiError && error.status === 404 ? 'not found' : 'failed')
      },
    )
    return () => controller.abort()
  }, [image.id])

  const answer = typeof placement === 'string' ? null : placement
  const placed = answer?.placed ? answer : null
  // The same objects in each render: a new request would zoom again.
  const layers = useMemo(
    () => (placed ? [{ id: image.id, placement: placed, visible: true }] : []),
    [image.id, placed],
  )
  const zoom = useMemo(() => ({ id: image.id }), [image.id])

  let picture
  if (placement === null) {
    picture = waiting
  } else if (placement === 'not found') {
    picture = removed
  } else if (placement === 'failed') {
    picture = <PlainPicture image={image} message="The map position could not be loaded." />
  } else if (placement.placed) {
    picture = (
      <LoadBoundary
        fallback={<PlainPicture image={image} message="The map could not be loaded." />}
      >
        <Suspense fallback={waiting}>
          <MapView layers={layers} zoom={zoom} />
        </Suspense>
      </LoadBoundary>
    )
  } else {
    picture = <PictureViewer image={image} />
  }

  return (
    // The picture takes the space that the details leave.
    <div className="flex h-full flex-col">
      <header className="flex items-start gap-4 border-b border-b-line bg-surface px-5 py-3 max-sm:px-4">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-10 gap-y-3">
          <h1 className="text-[1.125rem] wrap-anywhere">{image.original_name}</h1>
          {answer?.reason && <p className={note}>{BADGES[answer.reason]}</p>}
          {image.bands_assumed && <p className={note}>Band order assumed</p>}
          {placed?.source === 'control_points' && (
            <p className={note}>Position from control points</p>
          )}
          {placed?.approximate && <p className={note}>Approximate position</p>}
          <dl className="flex flex-wrap gap-x-7 gap-y-2 text-[0.875rem] leading-snug">
            <div>
              <dt className={label}>Size</dt>
              <dd className={value}>
                {image.width} × {image.height} pixels
              </dd>
            </div>
            <div>
              <dt className={label}>Bands</dt>
              <dd className={value}>{bandText(image)}</dd>
            </div>
            <div>
              <dt className={label}>Data type</dt>
              <dd className={value}>{image.data_type}</dd>
            </div>
            <div>
              <dt className={label}>CRS</dt>
              <dd className={value}>{placed?.crs ?? image.crs ?? 'No CRS'}</dd>
            </div>
            <div>
              <dt className={label}>Pixel size</dt>
              <dd className={value}>
                {image.pixel_size
                  ? `${image.pixel_size[0]} × ${image.pixel_size[1]} (CRS units)`
                  : 'Not known'}
              </dd>
            </div>
          </dl>
        </div>
        {children}
      </header>
      {picture}
    </div>
  )
}
