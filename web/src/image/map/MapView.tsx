// The map of the image layers, also without any, and the outlines and colours of
// parcels.
// This file and its imports are loaded only when a map is shown.
import { Grid3x3, Minus, Plus, Spline } from 'lucide-react'
import 'ol/ol.css'
import type ImageTileSource from 'ol/source/ImageTile.js'
import type UrlTile from 'ol/source/UrlTile.js'
import { useCallback, useEffect, useEffectEvent, useRef, useState } from 'react'
import { getConfig, type Config } from '../../shared/api.ts'
import IconButton from '../../shared/IconButton.tsx'
import { loadBasemapChoice, saveBasemapChoice } from './basemapChoice.ts'
import {
  createLayerMap,
  type Basemap,
  type Drawn,
  type LayerMap,
  type MapLayer,
  type Parcel,
  type Picture,
} from './mapSetup.ts'

// Tells when a tile of the source fails or loads. Returns how to stop that.
function watchTiles(source: UrlTile | ImageTileSource, setFailed: (failed: boolean) => void): () => void {
  const onError = () => setFailed(true)
  const onLoad = () => setFailed(false)
  source.on('tileloaderror', onError)
  source.on('tileloadend', onLoad)
  return () => {
    source.un('tileloaderror', onError)
    source.un('tileloadend', onLoad)
  }
}

// A new object zooms to that layer once.
export interface ZoomRequest {
  id: string
}

interface Props {
  layers: MapLayer[]
  zoom: ZoomRequest | null
  parcels?: Parcel[]
  pictures?: Picture[] // the colours of the parcels
  pictureOpacity?: number // 0 to 1
  drawing?: boolean
  onDrawn?(drawn: Drawn): void // the parent then sets drawing to false
  parcelZoom?: { id: number } | null // a new object zooms once
  onReady?(ready: boolean): void // true when the map is there, false when it goes
}

// The requested zoom, to a layer or to a parcel. The latest one wins.
type Waiting = { layer: string } | { parcel: number }

// A zoom needs the size of the frame, and one to a layer needs its layer. Until
// then, it waits.
function zoomWhenSized(layerMap: LayerMap, waiting: { current: Waiting | null }) {
  const size = layerMap.map.getSize()
  const request = waiting.current
  if (request === null || !size?.[0] || !size[1]) return
  if ('parcel' in request) {
    layerMap.fitParcel(request.parcel)
  } else {
    if (!layerMap.sourceOf(request.layer)) return
    layerMap.fitLayer(request.layer)
  }
  waiting.current = null
}

export default function MapView({
  layers,
  zoom,
  parcels,
  pictures,
  pictureOpacity = 1,
  drawing,
  onDrawn,
  parcelZoom,
  onReady,
}: Props) {
  const targetRef = useRef<HTMLDivElement>(null)
  const mapRef = useRef<LayerMap>(null)
  const waitingRef = useRef<Waiting>(null)
  // How to stop watching the tiles of each layer.
  const watchedRef = useRef(new Map<string, () => void>())
  const [config, setConfig] = useState<Config | null>(null)
  const [chosen, setChosen] = useState<Basemap>(loadBasemapChoice)
  // The basemaps that were asked for, and those that have failed.
  const basemapsRef = useRef(new Set<Basemap>())
  const [failedBasemaps, setFailedBasemaps] = useState<Partial<Record<Basemap, boolean>>>({})
  // The layers that have a failed tile, also the hidden ones.
  const [failed, setFailed] = useState<ReadonlySet<string>>(new Set<string>())

  const setLayerFailed = useCallback((id: string, isFailed: boolean) => {
    setFailed((before) => {
      if (before.has(id) === isFailed) return before
      const after = new Set(before)
      if (isFailed) after.add(id)
      else after.delete(id)
      return after
    })
  }, [])

  const tellReady = useEffectEvent((ready: boolean) => onReady?.(ready))

  // The effects below use this map, so this one must stay the first.
  useEffect(() => {
    const layerMap = createLayerMap(targetRef.current!)
    const { map } = layerMap
    mapRef.current = layerMap
    // The whole world. Without a view, a map that is never fitted draws
    // nothing, not even the basemap. The largest resolution is twice the world.
    const view = map.getView()
    view.setCenter([0, 0])
    view.setResolution(view.getMaxResolution() / 2)
    const watched = watchedRef.current
    const basemaps = basemapsRef.current

    const onSize = () => zoomWhenSized(layerMap, waitingRef)
    map.on('change:size', onSize)

    const controller = new AbortController()
    getConfig(controller.signal)
      .then((config) => {
        if (controller.signal.aborted) return
        setConfig(config)
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailedBasemaps({ raster: true, vector: true })
      })

    // Told a moment later: StrictMode removes its first map at once, and the
    // parent should not hear of that one.
    let told = false
    queueMicrotask(() => {
      if (controller.signal.aborted) return
      told = true
      tellReady(true)
    })

    return () => {
      if (told) tellReady(false)
      controller.abort()
      basemaps.clear()
      watched.forEach((stop) => stop())
      watched.clear()
      map.setTarget(undefined)
      map.dispose()
    }
  }, [])

  const hasVector = Boolean(config?.basemap_vector_url)
  const basemap: Basemap = hasVector ? chosen : 'raster'

  // Each basemap is loaded when it is first shown, not before: only then does
  // its provider learn where the image is.
  useEffect(() => {
    if (!config) return
    const layerMap = mapRef.current!
    const asked = basemapsRef.current
    const setFailed = (isFailed: boolean) =>
      setFailedBasemaps((before) => ({ ...before, [basemap]: isFailed }))

    if (!asked.has(basemap)) {
      asked.add(basemap)
      if (basemap === 'raster') {
        const source = layerMap.addBasemap(config)
        if (source) watchTiles(source, setFailed)
      } else {
        layerMap
          .addVectorBasemap(config.basemap_vector_url)
          .then((sources) => {
            setFailed(false)
            sources.forEach((source) => watchTiles(source, setFailed))
          })
          .catch(() => {
            // The next press on the button tries again.
            asked.delete(basemap)
            setFailed(true)
          })
      }
    }
    layerMap.showBasemap(basemap)
  }, [config, basemap])

  function changeBasemap() {
    const next = basemap === 'raster' ? 'vector' : 'raster'
    setChosen(next)
    saveBasemapChoice(next)
  }

  useEffect(() => {
    const layerMap = mapRef.current!
    const watched = watchedRef.current
    layerMap.setLayers(layers)
    for (const [id, stop] of watched) {
      if (layers.some((layer) => layer.id === id)) continue
      // A removed layer ends its request.
      const waiting = waitingRef.current
      if (waiting && 'layer' in waiting && waiting.layer === id) waitingRef.current = null
      stop()
      watched.delete(id)
      setLayerFailed(id, false)
    }
    for (const { id } of layers) {
      if (watched.has(id)) continue
      watched.set(
        id,
        watchTiles(layerMap.sourceOf(id)!, (isFailed) => setLayerFailed(id, isFailed)),
      )
    }
    zoomWhenSized(layerMap, waitingRef)
  }, [layers, setLayerFailed])

  // After the layers: a request can name a layer that is new in the same render.
  useEffect(() => {
    if (!zoom) return
    waitingRef.current = { layer: zoom.id }
    zoomWhenSized(mapRef.current!, waitingRef)
  }, [zoom])

  useEffect(() => {
    mapRef.current!.setParcels(parcels ?? [])
  }, [parcels])

  useEffect(() => {
    mapRef.current!.setPictures(pictures ?? [], pictureOpacity)
  }, [pictures, pictureOpacity])

  // After the parcels: a request can name one that is new in the same render.
  useEffect(() => {
    if (!parcelZoom) return
    waitingRef.current = { parcel: parcelZoom.id }
    zoomWhenSized(mapRef.current!, waitingRef)
  }, [parcelZoom])

  const tellDrawn = useEffectEvent((drawn: Drawn) => onDrawn?.(drawn))
  useEffect(() => {
    if (!drawing) return
    return mapRef.current!.startDrawing((drawn) => tellDrawn(drawn))
  }, [drawing])

  const imageFailed = layers.some((layer) => layer.visible && failed.has(layer.id))
  const nothingToFit = !layers.some((layer) => layer.visible)

  return (
    <div className="picture">
      {/* styles.css finds the credit of the map by `map-target`. */}
      <div className="map-target absolute inset-0" ref={targetRef} />
      {/* Above the attribution, which can take two lines on a narrow screen. A
          drag on a message moves the map. */}
      <div className="pointer-events-none absolute right-4 bottom-14 left-4 flex flex-col items-start gap-2">
        {failedBasemaps[basemap] && (
          <p className="message picture-message" role="alert">
            The basemap could not be loaded.
          </p>
        )}
        {imageFailed && (
          <p className="message picture-message" role="alert">
            Some parts of the image could not be loaded.
          </p>
        )}
      </div>
      <div className="zoom">
        <IconButton
          aria-label="Zoom in"
          tooltip="Zoom in"
          onClick={() => mapRef.current?.zoomBy(1)}
        >
          <Plus size={18} />
        </IconButton>
        <IconButton
          aria-label="Zoom out"
          tooltip="Zoom out"
          onClick={() => mapRef.current?.zoomBy(-1)}
        >
          <Minus size={18} />
        </IconButton>
        <button type="button" disabled={nothingToFit} onClick={() => mapRef.current?.fitTop()}>
          Fit
        </button>
        {hasVector && (
          <IconButton
            aria-label={basemap === 'raster' ? 'Show the vector map' : 'Show the raster map'}
            tooltip={basemap === 'raster' ? 'Show the vector map' : 'Show the raster map'}
            onClick={changeBasemap}
          >
            {basemap === 'raster' ? <Spline size={18} /> : <Grid3x3 size={18} />}
          </IconButton>
        )}
      </div>
    </div>
  )
}
