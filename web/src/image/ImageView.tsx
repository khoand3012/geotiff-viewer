import { lazy, Suspense, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import type { ImageRecord } from '../shared/api.ts'
import FailureNotice from '../shared/FailureNotice.tsx'
import { bandText, crsText, pixelSizeText, positionNotes } from '../shared/imageText.ts'
import LoadBoundary from '../shared/LoadBoundary.tsx'
import type { Images } from '../shared/useImages.ts'
import { recolour } from './map/recolour.ts'
import PictureViewer from './picture/PictureViewer.tsx'
import { loadClassColours, saveClassColours, type ClassColours } from './sidebar/classColours.ts'
import { placedOf, useLayers } from './sidebar/layers.ts'
import { useParcels } from './sidebar/parcels.ts'
import { filterStyle } from './sidebar/rendering.ts'
import RenderingFilters from './sidebar/RenderingFilters.tsx'
import Sidebar, { type Tab } from './sidebar/Sidebar.tsx'
import { useFileDrop } from './sidebar/useFileDrop.ts'

// The map and OpenLayers are loaded only when it is shown.
const MapView = lazy(() => import('./map/MapView.tsx'))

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
  images: Images // of the page, so that an upload outlives the viewer
  children?: ReactNode
}

// The details, the sidebar and the map or the picture. The parent gives the
// height. Children, such as a close button, go at the end of the details.
export default function ImageView(props: Props) {
  // The key removes the layers, the map and the messages of the image before.
  return <OneImage key={props.image.id} {...props} />
}

function OneImage({ image, images, children }: Props) {
  const layers = useLayers(image)
  const [tab, setTab] = useState<Tab>('layers')
  const [collapsed, setCollapsed] = useState(false)
  // A new object moves the map, so it is changed only to zoom.
  const [zoom, setZoom] = useState({ id: image.id })

  // The parcels are held here, so that another tab keeps them.
  const parcels = useParcels(layers.layers)
  const [parcelZoom, setParcelZoom] = useState<{ id: number } | null>(null)
  const [mapReady, setMapReady] = useState(false)
  // The colours of the parcels on the map, the opacity in percent.
  const [colours, setColours] = useState({ on: true, opacity: 70 })
  // The colours of the land classes that the user chose.
  const [classColours, setClassColours] = useState(loadClassColours)
  // The image that is drawn on, and if the sidebar was collapsed for it.
  const [drawing, setDrawing] = useState<{ image: string; collapsed: boolean } | null>(null)

  function showTab(next: Tab) {
    setTab(next)
    if (next === 'ndvi') parcels.open()
  }

  function changeClassColours(next: ClassColours) {
    setClassColours(next)
    saveClassColours(next)
  }

  function draw() {
    // In a narrow window, the sidebar covers the map. The same limit as max-sm.
    const narrow = window.matchMedia('(width < 40rem)').matches
    setDrawing({ image: parcels.chosen!.image.id, collapsed: narrow })
    if (narrow) setCollapsed(true)
  }

  function endDrawing() {
    setDrawing(null)
    if (drawing?.collapsed) setCollapsed(false)
  }

  // Another tab (also for a dropped file), a lost map or a removed image ends it.
  const lost =
    drawing &&
    (tab !== 'ndvi' ||
      !mapReady ||
      !layers.layers.some((layer) => layer.image.id === drawing.image))
  if (lost) endDrawing()

  // Escape ends the drawing, wherever the focus is. The viewer stays open.
  useEffect(() => {
    if (!drawing) return
    const cancel = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      event.preventDefault()
      endDrawing()
    }
    document.addEventListener('keydown', cancel)
    return () => document.removeEventListener('keydown', cancel)
  })

  // The header is about the clicked image, also when its layer is gone.
  const own = layers.layers.find((layer) => layer.image.id === image.id)
  const answer = layers.firstPlacement
  const placed = answer?.placed ? answer : null
  const position = answer && positionNotes(answer)

  // The same list until a layer changes, as the map needs.
  const mapLayers = useMemo(
    () =>
      layers.layers.flatMap((layer) => {
        const placement = placedOf(layer)
        if (!placement) return []
        const tiles = layer.display?.tiles ?? placement.tiles
        const { image, visible, rendering } = layer
        const opacity = rendering.opacity / 100
        const filter = filterStyle(rendering)
        return [{ id: image.id, placement: { ...placement, tiles }, visible, opacity, filter }]
      }),
    [layers.layers],
  )

  // The colours of the chosen image. The same list for another opacity.
  const { shapes, results } = parcels
  const chosen = parcels.chosen?.image.id
  const pictures = useMemo(
    () =>
      shapes.flatMap(({ id }) => {
        const value = results[id]?.find((result) => result.image === chosen)?.value
        const picture = typeof value === 'object' && 'picture' in value ? value.picture : null
        if (!colours.on || !picture) return []
        const { png, extent, colors } = picture
        const wanted = colors.map((colour, i) => classColours[i] ?? colour)
        const url = `data:image/png;base64,${recolour(png, wanted)}`
        return [{ id, url, pixels: png, extent }]
      }),
    [shapes, results, chosen, colours.on, classColours],
  )

  // Without its own layer, the frame shows the map. A map that is shown also
  // stays while the clicked image is added again: a new one would lose the view.
  // At its first load, there is no answer yet.
  const [hadMap, setHadMap] = useState(false)
  const addedAgain = own?.placement === 'loading' && answer !== null
  const showMap = mapLayers.length > 0 || !own || (hadMap && addedAgain)
  if (showMap !== hadMap) setHadMap(showMap)

  // An upload can end after the viewer is closed.
  const mounted = useRef(true)
  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
    }
  }, [])

  function open(added: ImageRecord) {
    layers.add(added)
    setZoom({ id: added.id })
  }

  async function upload(files: File[]) {
    // The progress and the messages are in this tab.
    setTab('images')
    setCollapsed(false)
    if (files.length > 1) {
      images.setUploadMessage('Drop one file at a time.')
      return
    }
    const added = await images.startUpload(files[0])
    if (added && mounted.current) open(added)
  }

  const drop = useFileDrop(upload)

  let picture
  if (showMap) {
    picture = (
      <LoadBoundary
        fallback={<PlainPicture image={image} message="The map could not be loaded." />}
      >
        <Suspense fallback={waiting}>
          <MapView
            layers={mapLayers}
            zoom={zoom}
            parcels={parcels.shapes}
            pictures={pictures}
            pictureOpacity={colours.opacity / 100}
            drawing={drawing !== null}
            onDrawn={({ outline, area }) => {
              parcels.add(outline, area)
              endDrawing()
            }}
            parcelZoom={parcelZoom}
            onReady={(ready) => {
              setMapReady(ready)
              // A new map would zoom to the old parcel instead of its layer.
              if (!ready) setParcelZoom(null)
            }}
          />
        </Suspense>
      </LoadBoundary>
    )
  } else if (own.placement === 'loading') {
    picture = waiting
  } else if (own.placement === 'not found') {
    picture = removed
  } else if (own.placement === 'failed') {
    picture = <PlainPicture image={image} message="The map position could not be loaded." />
  } else {
    picture = <PictureViewer image={image} />
  }

  return (
    // The row below takes the space that the details leave. A dropped file is
    // uploaded wherever it lands in the viewer.
    <div className="relative flex h-full flex-col" {...drop.handlers}>
      <header className="flex items-start gap-4 border-b border-b-line bg-surface px-5 py-3 max-sm:px-4">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-10 gap-y-3">
          <h1 className="text-[1.125rem] wrap-anywhere">{image.original_name}</h1>
          {position?.badge && <p className={note}>{position.badge}</p>}
          {image.bands_assumed && <p className={note}>Band order assumed</p>}
          {position?.notes.map((text) => (
            <p key={text} className={note}>
              {text}
            </p>
          ))}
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
              <dd className={value}>{crsText(image, placed)}</dd>
            </div>
            <div>
              <dt className={label}>Pixel size</dt>
              <dd className={value}>{pixelSizeText(image)}</dd>
            </div>
          </dl>
        </div>
        {children}
      </header>
      {/* The filters that the layers of the map name. */}
      <RenderingFilters renderings={layers.layers.map((layer) => layer.rendering)} />
      {/* In a narrow window, the sidebar lies over the picture. */}
      <div className="relative flex min-h-0 flex-1">
        <Sidebar
          tab={tab}
          onTab={showTab}
          collapsed={collapsed}
          onCollapsed={(next) => {
            // The user's own choice: the sidebar stays as it is then.
            if (next) setDrawing(null)
            setCollapsed(next)
          }}
          ndvi={{
            parcels,
            mapReady,
            drawing: drawing !== null,
            colours,
            onColours: setColours,
            classColours,
            onClassColours: changeClassColours,
            onDraw: draw,
            onCancelDrawing: endDrawing,
            onZoomParcel: (id) => {
              if (mapReady) setParcelZoom({ id })
            },
          }}
          images={images}
          layers={layers}
          onZoom={(id) => setZoom({ id })}
          onAdd={open}
          onFiles={upload}
          onRemoved={(deleted) => layers.remove(deleted.id)}
        />
        <div className="flex min-w-0 flex-1 flex-col">{picture}</div>
      </div>
      {/* Here, so that it is inside the dialog: nothing outside it can be pressed. */}
      <FailureNotice failures={images.failures} onClose={images.dismissFailure} />
      {drop.dragging && (
        // It takes no events, so that it causes no "drag leave".
        <p className="pointer-events-none absolute inset-0 z-30 m-0 grid place-content-center border-2 border-dashed border-accent bg-[rgb(0_0_0/60%)] text-[1.125rem] font-medium">
          Drop the file to upload it
        </p>
      )}
    </div>
  )
}
