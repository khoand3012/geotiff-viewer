// The OpenLayers map: the image layers, their tile grids, and the outlines and
// colours of parcels. No React.
import type { Coordinate } from 'ol/coordinate.js'
import Attribution from 'ol/control/Attribution.js'
import Feature from 'ol/Feature.js'
import Polygon from 'ol/geom/Polygon.js'
import { never } from 'ol/events/condition.js'
import { defaults } from 'ol/interaction/defaults.js'
import Draw from 'ol/interaction/Draw.js'
import LayerGroup from 'ol/layer/Group.js'
import ImageLayer from 'ol/layer/Image.js'
import TileLayer from 'ol/layer/Tile.js'
import VectorLayer from 'ol/layer/Vector.js'
import Map from 'ol/Map.js'
import ImageStatic from 'ol/source/ImageStatic.js'
import ImageTileSource from 'ol/source/ImageTile.js'
import UrlTile from 'ol/source/UrlTile.js'
import VectorSource from 'ol/source/Vector.js'
import XYZ from 'ol/source/XYZ.js'
import { getArea } from 'ol/sphere.js'
import Fill from 'ol/style/Fill.js'
import Stroke from 'ol/style/Stroke.js'
import Style from 'ol/style/Style.js'
import Text from 'ol/style/Text.js'
import TileGrid from 'ol/tilegrid/TileGrid.js'
import { expandUrl, pickUrl, renderXYZTemplate } from 'ol/uri.js'
import View from 'ol/View.js'
import type { Config, Placed } from '../../shared/api.ts'

const HALF_WORLD = 20037508.342789244 // metres, in Web Mercator
const TILE_SIZE = 512 // of the image tiles
const BASEMAP_MAX_ZOOM = 19
const MOST_CORNERS = 1000 // of an outline, as on the server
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

export type Outline = [number, number][] // EPSG:3857, open

export interface Parcel {
  id: number // the number on the map
  outline: Outline
}

// The classes of the pixels of one parcel, as colours.
export interface Picture {
  id: number // of the parcel
  url: string
  // Without the colours. The same pixels at the same place: only the colours changed.
  pixels: string
  extent: [number, number, number, number] // EPSG:3857
}

// The layer of one picture on the map.
interface ParcelPicture {
  layer: ImageLayer<ImageStatic>
  pixels: string
  url: string // the newest one that is wanted
  loading: boolean // another one, to replace the one of the layer
}

export interface Drawn {
  outline: Outline
  area: number // square metres on the ground
}

// A dark edge below a light line, so that it is seen on every image.
const EDGE = new Style({ stroke: new Stroke({ color: '#000', width: 4 }) })
const LINE = new Stroke({ color: '#fff', width: 2 })

function outlineStyle(number: string): Style[] {
  const text = new Text({
    text: number,
    font: 'bold 14px sans-serif',
    fill: new Fill({ color: '#fff' }),
    stroke: new Stroke({ color: '#000', width: 4 }),
    overflow: true, // also on a parcel that is smaller than its number
  })
  return [EDGE, new Style({ stroke: LINE, text })]
}

// The ring of the polygon without its last corner, which is the first one again,
// and without a corner that comes twice in a row: the server refuses that.
function openOutline(polygon: Polygon): Outline {
  const ring = polygon.getCoordinates()[0] as Outline
  const same = (a: number[], b: number[]) => a[0] === b[0] && a[1] === b[1]
  return ring.filter((corner, i) => i + 1 < ring.length && !same(corner, ring[i + 1]))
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
  setParcels(parcels: Parcel[]): void // their outlines, above all layers
  // Above all layers, below the outlines. The opacity is 0 to 1.
  setPictures(pictures: Picture[], opacity: number): void
  fitParcel(id: number): void // as fitLayer; an unknown id does nothing
  // One new outline, with the mouse or a finger. Returns how to end it early.
  startDrawing(onDrawn: (drawn: Drawn) => void): () => void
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

  const outlines = new VectorSource<Feature<Polygon>>()
  const outlineLayer = new VectorLayer({
    source: outlines,
    // A name of its own, else the filter of an image layer can change the lines.
    className: 'ol-layer outline-layer',
    // Above all image layers and basemaps, and below the sketch of a drawing.
    zIndex: Number.MAX_SAFE_INTEGER,
    style: (feature) => outlineStyle(String(feature.getId())),
  })
  // Not in map.getLayers(): these are the image layers and the basemaps.
  outlineLayer.setMap(map)
  // By parcel, not in map.getLayers() either. Kept, so that only a picture that
  // changes is loaded again.
  const pictureLayers = new globalThis.Map<number, ParcelPicture>()
  let drawing: Draw | undefined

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
      // After a new display, OpenLayers draws tiles of the old one where the new
      // ones are missing. That is right until the view is loaded once. Later, the
      // old colours would flash when the map moves, so forget the old addresses.
      // Not in the documented API of OpenLayers: a test uses the real renderer.
      const renderer = tileLayer.getRenderer()
      if (renderer?.renderComplete) renderer.getStaleKeys().length = 0
    })
    drawn.set(id, tileLayer)
    map.addLayer(tileLayer)
    return tileLayer
  }

  // Never smoothed: a mix of two colours is not a class.
  const pictureSource = ({ url, extent }: Pick<Picture, 'url' | 'extent'>) =>
    new ImageStatic({ url, imageExtent: extent, interpolate: false })

  // Puts the newest colours on the map. A new source shows nothing until its
  // picture is loaded, so it is loaded first: the parcel would blink. Only one
  // loads at a time, and only the newest waits for it, so that the map follows a
  // drag over the colours.
  function recolourPicture(id: number, parcel: ParcelPicture) {
    const { layer, url } = parcel
    if (parcel.loading || layer.getSource()!.getUrl() === url) return
    const extent = layer.getSource()!.getImageExtent() as Picture['extent']
    const next = pictureSource({ url, extent })
    parcel.loading = true
    const end = (loaded: boolean) => {
      // The parcel can be gone, or have another picture now.
      if (pictureLayers.get(id) !== parcel) return
      parcel.loading = false
      // Not when the colours of the layer are wanted again.
      if (loaded && parcel.url !== layer.getSource()!.getUrl()) layer.setSource(next)
      // Not again after a failure: the same one would fail again.
      if (parcel.url !== url) recolourPicture(id, parcel)
    }
    next.once('imageloadend', () => end(true))
    next.once('imageloaderror', () => end(false))
    next.getImage(extent, 1, 1, map.getView().getProjection())!.load()
  }

  function fit(extent: number[]) {
    const padding = [FIT_PADDING, FIT_PADDING, FIT_PADDING, FIT_PADDING]
    map.getView().fit(extent, { padding })
  }

  function fitLayer(id: string) {
    const layer = current.find((layer) => layer.id === id)
    if (layer) fit(layer.placement.extent)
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
        // A new display. The layer keeps its old tiles until those of the view are here.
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
    setParcels(parcels) {
      outlines.clear()
      outlines.addFeatures(
        parcels.map(({ id, outline }) => {
          const feature = new Feature(new Polygon([[...outline, outline[0]]]))
          feature.setId(id)
          return feature
        }),
      )
    },
    setPictures(pictures, opacity) {
      for (const [id, { layer, pixels }] of pictureLayers) {
        // Also the place: two images can give the same pixels.
        const extent = layer.getSource()!.getImageExtent().join()
        const kept = pictures.some(
          (picture) =>
            picture.id === id && picture.pixels === pixels && picture.extent.join() === extent,
        )
        if (kept) continue
        layer.setMap(null)
        pictureLayers.delete(id)
      }
      let faded = false
      for (const picture of pictures) {
        const { id, url, pixels } = picture
        let parcel = pictureLayers.get(id)
        if (!parcel) {
          const layer = new ImageLayer({
            source: pictureSource(picture),
            // Else the filter of an image layer can change the colours.
            className: 'ol-layer parcel-colours',
            zIndex: Number.MAX_SAFE_INTEGER - 1,
          })
          layer.setMap(map)
          parcel = { layer, pixels, url, loading: false }
          pictureLayers.set(id, parcel)
        }
        parcel.url = url
        recolourPicture(id, parcel)
        faded ||= parcel.layer.getOpacity() !== opacity
        parcel.layer.setOpacity(opacity)
      }
      // A layer that is not in map.getLayers() draws no frame for a new opacity.
      if (faded) map.render()
    },
    fitParcel(id) {
      const extent = outlines.getFeatureById(id)?.getGeometry()?.getExtent()
      if (extent) fit(extent)
    },
    startDrawing(onDrawn) {
      if (drawing) map.removeInteraction(drawing)
      // stopClick: no click comes from the clicks of a drawing. So the
      // double-click that finishes it does not zoom, also after it is removed.
      // freehandCondition: else Shift and a drag draws by hand.
      // maxPoints: the server takes no more corners. The last one ends the drawing.
      const draw = new Draw({
        type: 'Polygon',
        maxPoints: MOST_CORNERS,
        stopClick: true,
        freehandCondition: never,
      })
      drawing = draw
      const end = () => {
        map.removeInteraction(draw)
      }
      draw.on('drawend', ({ feature }) => {
        const polygon = feature.getGeometry() as Polygon
        const outline = openOutline(polygon)
        // Not a parcel: the drawing stays on for a new try. A corner can also
        // come again later, so different corners are counted.
        if (new Set(outline.map((corner) => corner.join())).size < 3) return
        end()
        onDrawn({ outline, area: getArea(polygon) })
      })
      map.addInteraction(draw)
      return end
    },
  }
}
