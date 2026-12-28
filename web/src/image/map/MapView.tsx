// The map of one placed image. This file and its imports are loaded only when
// an image is placed.
import 'ol/ol.css'
import type ImageTileSource from 'ol/source/ImageTile.js'
import type XYZ from 'ol/source/XYZ.js'
import { useEffect, useRef, useState } from 'react'
import { getConfig, type Placed } from '../../shared/api.ts'
import { createImageMap, type ImageMap } from './mapSetup.ts'

// Tells when a tile of the source fails or loads. Returns how to stop that.
function watchTiles(source: XYZ | ImageTileSource, setFailed: (failed: boolean) => void): () => void {
  const onError = () => setFailed(true)
  const onLoad = () => setFailed(false)
  source.on('tileloaderror', onError)
  source.on('tileloadend', onLoad)
  return () => {
    source.un('tileloaderror', onError)
    source.un('tileloadend', onLoad)
  }
}

export default function MapView({ placement }: { placement: Placed }) {
  const targetRef = useRef<HTMLDivElement>(null)
  const mapRef = useRef<ImageMap>(null)
  const [basemapFailed, setBasemapFailed] = useState(false)
  const [imageFailed, setImageFailed] = useState(false)

  useEffect(() => {
    const imageMap = createImageMap(targetRef.current!, placement)
    const { map } = imageMap
    mapRef.current = imageMap
    const stops = [watchTiles(imageMap.imageSource, setImageFailed)]

    // The first fit needs the size of the frame. Later, the user's view stays.
    function fitFirst() {
      const size = map.getSize()
      if (!size?.[0] || !size[1]) return
      map.un('change:size', fitFirst)
      imageMap.fit()
    }
    map.on('change:size', fitFirst)
    fitFirst()

    const controller = new AbortController()
    getConfig(controller.signal)
      .then((config) => {
        if (controller.signal.aborted) return
        const basemap = imageMap.addBasemap(config)
        if (basemap) stops.push(watchTiles(basemap, setBasemapFailed))
      })
      .catch(() => {
        if (!controller.signal.aborted) setBasemapFailed(true)
      })

    return () => {
      controller.abort()
      stops.forEach((stop) => stop())
      map.setTarget(undefined)
      map.dispose()
    }
  }, [placement])

  return (
    <div className="picture">
      {/* styles.css finds the credit of the map by `map-target`. */}
      <div className="map-target absolute inset-0" ref={targetRef} />
      {/* Above the attribution, which can take two lines on a narrow screen. A
          drag on a message moves the map. */}
      <div className="pointer-events-none absolute right-4 bottom-14 left-4 flex flex-col items-start gap-2">
        {basemapFailed && (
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
        <button type="button" aria-label="Zoom in" onClick={() => mapRef.current?.zoomBy(1)}>
          +
        </button>
        <button type="button" aria-label="Zoom out" onClick={() => mapRef.current?.zoomBy(-1)}>
          −
        </button>
        <button type="button" onClick={() => mapRef.current?.fit()}>
          Fit
        </button>
      </div>
    </div>
  )
}
