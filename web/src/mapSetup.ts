// The OpenLayers map of one image: its layers and tile grid. No React.
import Attribution from 'ol/control/Attribution.js'
import { defaults } from 'ol/interaction/defaults.js'
import TileLayer from 'ol/layer/Tile.js'
import Map from 'ol/Map.js'
import XYZ from 'ol/source/XYZ.js'
import TileGrid from 'ol/tilegrid/TileGrid.js'
import View from 'ol/View.js'
import type { Config, Placed } from './api.ts'

const HALF_WORLD = 20037508.342789244 // metres, in Web Mercator
const TILE_SIZE = 512 // of the image tiles
const BASEMAP_MAX_ZOOM = 19
const FIT_PADDING = 40 // pixels around the image

// The metres of one pixel at each zoom from 0, for tiles of the image.
function resolutionsTo(maxZoom: number): number[] {
  return Array.from({ length: maxZoom + 1 }, (_, z) => (2 * HALF_WORLD) / TILE_SIZE / 2 ** z)
}

// The server counts tiles from the top left corner of the world. So createXYZ
// with an extent is wrong here: it counts from the corner of the image.
export function imageTileGrid(placement: Placed): TileGrid {
  return new TileGrid({
    origin: [-HALF_WORLD, HALF_WORLD],
    extent: placement.extent,
    minZoom: placement.min_zoom,
    resolutions: resolutionsTo(placement.max_zoom),
    tileSize: TILE_SIZE,
  })
}

export interface ImageMap {
  map: Map
  imageSource: XYZ
  addBasemap(config: Config): XYZ | null // null for an empty address
  fit(): void // the whole image, with 40 pixels around it
  zoomBy(steps: number): void
}

export function createImageMap(target: HTMLElement, placement: Placed): ImageMap {
  const imageSource = new XYZ({
    url: placement.tiles,
    tileGrid: imageTileGrid(placement),
    wrapX: false,
  })
  // Resolutions, not zoom numbers: OpenLayers counts zooms for 256-pixel tiles.
  const resolutions = resolutionsTo(placement.max_zoom)
  const view = new View({
    minResolution: resolutions[placement.max_zoom],
    // Twice the world in 512 pixels, so that a phone can also show the whole
    // world. showFullExtent stops the zoom at the world.
    maxResolution: 2 * resolutions[0],
    // Without this, a wide map cannot show the whole world.
    showFullExtent: true,
    enableRotation: false,
  })
  const map = new Map({
    target,
    view,
    layers: [new TileLayer({ source: imageSource })],
    controls: [new Attribution({ collapsible: false })],
    interactions: defaults({ altShiftDragRotate: false, pinchRotate: false }),
  })

  return {
    map,
    imageSource,
    addBasemap({ basemap_url, basemap_attribution }) {
      if (!basemap_url) return null
      const source = new XYZ({
        url: basemap_url,
        attributions: basemap_attribution,
        maxZoom: BASEMAP_MAX_ZOOM,
      })
      map.getLayers().insertAt(0, new TileLayer({ source }))
      return source
    },
    fit() {
      const padding = [FIT_PADDING, FIT_PADDING, FIT_PADDING, FIT_PADDING]
      view.fit(placement.extent, { padding })
    },
    zoomBy(steps) {
      const zoom = view.getZoom()
      if (zoom !== undefined) view.setZoom(zoom + steps)
    },
  }
}
