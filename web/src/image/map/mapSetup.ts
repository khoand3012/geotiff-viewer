// The OpenLayers map: the image layers and their tile grids. No React.
import type { Coordinate } from 'ol/coordinate.js'
import Attribution from 'ol/control/Attribution.js'
import { defaults } from 'ol/interaction/defaults.js'
import LayerGroup from 'ol/layer/Group.js'
import TileLayer from 'ol/layer/Tile.js'
import Map from 'ol/Map.js'
import ImageTileSource from 'ol/source/ImageTile.js'
import UrlTile from 'ol/source/UrlTile.js'
import XYZ from 'ol/source/XYZ.js'
import TileGrid from 'ol/tilegrid/TileGrid.js'
import { expandUrl, pickUrl, renderXYZTemplate } from 'ol/uri.js'
import View from 'ol/View.js'
import type { Config, Placed } from '../../shared/api.ts'

const HALF_WORLD = 20037508.342789244 // metres, in Web Mercator
const TILE_SIZE = 512 // of the image tiles
const BASEMAP_MAX_ZOOM = 19
const EMPTY_MAX_ZOOM = 19 // the closest zoom of a map without an image
const FIT_PADDING = 40 // pixels around a fitted image
// A firewall can drop requests without an answer. After this time, a basemap
// tile fails. Image tiles have no limit: the server can need longer.
const BASEMAP_TIMEOUT = 10_000 // ms
// Basemap and image tiles share one queue. The default of 16 is too small: that
// many hanging basemap tiles would stop the image tiles.
const MAX_TILES_LOADING = 64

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

// Loads one basemap picture. It fails after BASEMAP_TIMEOUT, and it stops when
// the signal aborts: OpenLayers then disposes the tile. No crossOrigin, so that
// a server without CORS headers works too.
function loadPicture(address: string, signal: AbortSignal): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const picture = new Image()
    function end() {
      clearTimeout(timer)
      signal.removeEventListener('abort', stop)
      picture.onload = picture.onerror = null
    }
    function fail() {
      end()
      reject(new Error('The basemap tile could not be loaded.'))
    }
    function stop() {
      fail()
      picture.src = '' // Stops the request.
    }
    const timer = setTimeout(stop, BASEMAP_TIMEOUT)
    signal.addEventListener('abort', stop)
    picture.onload = () => {
      end()
      resolve(picture)
    }
    picture.onerror = fail
    picture.src = address
  })
}

export type Basemap = 'raster' | 'vector'

export interface MapLayer {
  id: string
  placement: Placed
  visible: boolean
  opacity: number // 0 to 1
  filter?: string // the CSS value
}

export interface LayerMap {
  map: Map
  setLayers(layers: MapLayer[]): void // the first one is on top
  sourceOf(id: string): XYZ | undefined
  // null for an empty address
  addBasemap(config: Pick<Config, 'basemap_url' | 'basemap_attribution'>): ImageTileSource | null
  // Loads the style and its sources. When this fails, it can be called again.
  addVectorBasemap(style: string): Promise<UrlTile[]>
  showBasemap(kind: Basemap): void // hides the other one
  fitLayer(id: string): void // also a hidden layer; 40 pixels around it
  fitTop(): void // the first visible layer; none: does nothing
  zoomBy(steps: number): void
}

// The view of a map whose closest zoom is maxZoom. Its limits are fixed, so
// other limits need a new view.
function createView(maxZoom: number, center?: Coordinate, resolution?: number): View {
  // Resolutions, not zoom numbers: OpenLayers counts zooms for 256-pixel tiles.
  const resolutions = resolutionsTo(maxZoom)
  return new View({
    center,
    resolution,
    minResolution: resolutions[maxZoom],
    // Twice the world in 512 pixels, so that a phone can also show the whole
    // world. showFullExtent stops the zoom at the world.
    maxResolution: 2 * resolutions[0],
    // Without this, a wide map cannot show the whole world.
    showFullExtent: true,
    enableRotation: false,
  })
}

export function createLayerMap(target: HTMLElement): LayerMap {
  let maxZoom = EMPTY_MAX_ZOOM
  const map = new Map({
    target,
    view: createView(maxZoom),
    maxTilesLoading: MAX_TILES_LOADING,
    controls: [new Attribution({ collapsible: false })],
    interactions: defaults({ altShiftDragRotate: false, pinchRotate: false }),
  })
  // Draws at once in the new size. OpenLayers waits for the next frame, and an
  // empty strip would show at the edge while the sidebar slides.
  map.on('change:size', () => {
    if (map.getSize()) map.renderSync()
  })
  // The layers that are kept, so that a change of them loads no tile again.
  const drawn = new globalThis.Map<string, TileLayer<XYZ>>()
  let current: MapLayer[] = []
  let layersMade = 0 // for a class name of its own for each
  const basemaps: Partial<Record<Basemap, TileLayer<ImageTileSource> | LayerGroup>> = {}

  function addImageLayer(id: string, source: XYZ) {
    // OpenLayers draws neighbours with the same class name into one element, and
    // a filter would then change all of them.
    layersMade += 1
    const tileLayer = new TileLayer({ source, className: `ol-layer image-layer-${layersMade}` })
    // When the layer is drawn, its canvas is in its element. "prerender" would
    // do too: in OpenLayers 10.11, both events give the real canvas, also with
    // the vector basemap.
    tileLayer.on('postrender', (event) => {
      const element = (event.context as CanvasRenderingContext2D).canvas.parentElement
      const filter = current.find((layer) => layer.id === id)?.filter
      if (element) element.style.filter = filter ?? ''
    })
    drawn.set(id, tileLayer)
    map.addLayer(tileLayer)
    return tileLayer
  }

  function fitLayer(id: string) {
    const layer = current.find((layer) => layer.id === id)
    if (!layer) return
    const padding = [FIT_PADDING, FIT_PADDING, FIT_PADDING, FIT_PADDING]
    map.getView().fit(layer.placement.extent, { padding })
  }

  return {
    map,
    setLayers(layers) {
      const before = current
      current = layers
      for (const [id, tileLayer] of drawn) {
        if (layers.some((layer) => layer.id === id)) continue
        map.removeLayer(tileLayer)
        drawn.delete(id)
      }
      layers.forEach(({ id, placement, visible, opacity, filter }, index) => {
        let tileLayer = drawn.get(id)
        if (!tileLayer) {
          const source = new XYZ({
            url: placement.tiles,
            tileGrid: imageTileGrid(placement),
            wrapX: false,
          })
          tileLayer = addImageLayer(id, source)
        }
        // A new display. The layer keeps its old tiles until the new ones are here.
        const source = tileLayer.getSource()!
        if (source.getUrls()?.[0] !== placement.tiles) source.setUrl(placement.tiles)
        // Above the basemap, which has none: that counts as 0.
        tileLayer.setZIndex(layers.length - index)
        tileLayer.setVisible(visible)
        tileLayer.setOpacity(opacity)
        // The filter is set when the layer is drawn, so ask for that.
        if (filter !== before.find((layer) => layer.id === id)?.filter) tileLayer.changed()
      })

      const largest = layers.length
        ? Math.max(...layers.map((layer) => layer.placement.max_zoom))
        : EMPTY_MAX_ZOOM
      if (largest === maxZoom) return
      maxZoom = largest
      const view = map.getView()
      map.setView(createView(maxZoom, view.getCenter(), view.getResolution()))
    },
    sourceOf: (id) => drawn.get(id)?.getSource() ?? undefined,
    addBasemap({ basemap_url, basemap_attribution }) {
      if (!basemap_url) return null
      // The address can have a range of subdomains, such as {a-c}.
      const templates = expandUrl(basemap_url)
      const source = new ImageTileSource({
        attributions: basemap_attribution,
        maxZoom: BASEMAP_MAX_ZOOM,
        loader: (z, x, y, { maxY, signal }) =>
          loadPicture(renderXYZTemplate(pickUrl(templates, z, x, y), z, x, y, maxY), signal),
      })
      basemaps.raster = new TileLayer({ source })
      map.getLayers().insertAt(0, basemaps.raster)
      return source
    },
    async addVectorBasemap(style) {
      const group = new LayerGroup()
      basemaps.vector = group
      map.getLayers().insertAt(0, group)
      try {
        // Only for those who use it: this is a lot of code.
        const { apply } = await import('ol-mapbox-style')
        await apply(group, style, {
          // Else it loads fonts from another company, which then learns the
          // network address. The labels have a font of the computer.
          webfonts: false,
          // The same limit as for the raster tiles.
          transformRequest: (url) =>
            new Request(url, { signal: AbortSignal.timeout(BASEMAP_TIMEOUT) }),
        })
      } catch (error) {
        map.removeLayer(group)
        delete basemaps.vector
        throw error
      }
      return group
        .getLayersArray()
        .map((layer) => layer.getSource())
        .filter((source): source is UrlTile => source instanceof UrlTile)
    },
    showBasemap(kind) {
      basemaps.raster?.setVisible(kind === 'raster')
      basemaps.vector?.setVisible(kind === 'vector')
    },
    fitLayer,
    fitTop() {
      const top = current.find((layer) => layer.visible)
      if (top) fitLayer(top.id)
    },
    zoomBy(steps) {
      const view = map.getView()
      const zoom = view.getZoom()
      if (zoom !== undefined) view.setZoom(zoom + steps)
    },
  }
}
