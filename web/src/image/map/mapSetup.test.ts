import Attribution from 'ol/control/Attribution.js'
import DoubleClickZoom from 'ol/interaction/DoubleClickZoom.js'
import DragPan from 'ol/interaction/DragPan.js'
import Draw from 'ol/interaction/Draw.js'
import DragRotate from 'ol/interaction/DragRotate.js'
import PinchRotate from 'ol/interaction/PinchRotate.js'
import type Polygon from 'ol/geom/Polygon.js'
import LayerGroup from 'ol/layer/Group.js'
import type ImageLayer from 'ol/layer/Image.js'
import Layer from 'ol/layer/Layer.js'
import TileLayer from 'ol/layer/Tile.js'
import type VectorLayer from 'ol/layer/Vector.js'
import { fromLonLat, type Projection } from 'ol/proj.js'
import RenderEvent from 'ol/render/Event.js'
import ImageTileSource from 'ol/source/ImageTile.js'
import type ImageStatic from 'ol/source/ImageStatic.js'
import type VectorSource from 'ol/source/Vector.js'
import XYZ from 'ol/source/XYZ.js'
import type Style from 'ol/style/Style.js'
import TileQueue from 'ol/TileQueue.js'
import TileState from 'ol/TileState.js'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Placed } from '../../shared/api.ts'
import {
  createLayerMap,
  imageTileGrid,
  type LayerMap,
  type MapLayer,
  type Outline,
  type Picture,
} from './mapSetup.ts'

const apply = vi.hoisted(() => vi.fn())
vi.mock('ol-mapbox-style', () => ({ apply }))

// The example of the spec.
const placement: Placed = {
  placed: true,
  crs: 'EPSG:32651',
  source: 'geotransform',
  approximate: false,
  extent: [13467426.9, 1663470.9, 13472436.1, 1668511.3],
  min_zoom: 12,
  max_zoom: 15,
  tiles: '/api/images/abc/tiles/{z}/{x}/{y}?v=1',
}
const smallest = 78271.51696402048 / 2 ** 15

const config = {
  basemap_url: 'https://tiles.example/{z}/{x}/{y}.png',
  basemap_attribution: '© <a href="https://example.org">Example</a>',
}

// jsdom has no ResizeObserver.
class FakeResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

let made: LayerMap[] = []

beforeEach(() => vi.stubGlobal('ResizeObserver', FakeResizeObserver))

afterEach(() => {
  made.forEach(({ map }) => map.dispose())
  made = []
  document.body.replaceChildren()
  vi.unstubAllGlobals()
})

// jsdom has no layout. So give the frame a size and let OpenLayers read it.
function resize({ map }: LayerMap, width: number, height: number) {
  const target = map.getTargetElement()!
  target.style.cssText = 'padding: 0; border: 0 solid'
  Object.defineProperties(target, {
    offsetWidth: { configurable: true, value: width },
    offsetHeight: { configurable: true, value: height },
  })
  map.updateSize()
}

function createEmpty() {
  // In the page, so that jsdom gives it a computed style.
  const target = document.body.appendChild(document.createElement('div'))
  const layerMap = createLayerMap(target)
  made.push(layerMap)
  return layerMap
}

function layer(id: string, more: Partial<Placed> = {}, visible = true): MapLayer {
  const tiles = `/api/images/${id}/tiles/{z}/{x}/{y}?v=1`
  return { id, placement: { ...placement, tiles, ...more }, visible, opacity: 1 }
}

// A map with one image.
function create(more: Partial<Placed> = {}) {
  const layerMap = createEmpty()
  layerMap.setLayers([layer('abc', more)])
  return { ...layerMap, imageSource: layerMap.sourceOf('abc')! }
}

// The picture that gets an address while `start` runs.
function pictureFrom(start: () => void): HTMLImageElement {
  const set = vi.spyOn(HTMLImageElement.prototype, 'src', 'set')
  start()
  const picture = set.mock.contexts.at(-1) as HTMLImageElement
  set.mockRestore()
  return picture
}

describe('imageTileGrid', () => {
  it('counts tiles of 512 pixels from the top left corner of the world', () => {
    const grid = imageTileGrid(placement)
    expect(grid.getOrigin(12)).toEqual([-20037508.342789244, 20037508.342789244])
    expect(grid.getTileSize(12)).toBe(512)
    expect(grid.getMinZoom()).toBe(12)
    expect(grid.getMaxZoom()).toBe(15)
    expect(grid.getResolution(13)).toBeCloseTo(9.554628535647032, 9)
    // The tile in the middle of the image, in the numbering of the server.
    expect(grid.getTileCoordForCoordAndZ([13469931.5, 1665991.1], 13)).toEqual([13, 6849, 3755])
  })
})

describe('createLayerMap', () => {
  it('asks for tiles of the server, and only inside the extent', () => {
    const { map, imageSource } = create()
    const projection: Projection = map.getView().getProjection()
    const address = (z: number, x: number, y: number) =>
      imageSource.getTileUrlFunction()(
        imageSource.getTileCoordForTileUrlFunction([z, x, y], projection)!,
        1,
        projection,
      )

    expect(address(13, 6849, 3755)).toBe('/api/images/abc/tiles/13/6849/3755?v=1')
    expect(address(13, 6847, 3755)).toBeUndefined()
    expect(address(13, 6849, 3757)).toBeUndefined()
    expect(address(11, 1712, 938)).toBeUndefined()
    expect(address(16, 54795, 30043)).toBeUndefined()
    expect(imageSource.getWrapX()).toBe(false)
  })

  it('draws in the same moment when its size changes, and not without a frame', () => {
    const layerMap = createEmpty()
    const draw = vi.spyOn(layerMap.map, 'renderSync').mockImplementation(() => {})

    resize(layerMap, 800, 600)
    resize(layerMap, 700, 600)
    expect(draw).toHaveBeenCalledTimes(2)

    layerMap.map.setTarget(undefined)
    expect(draw).toHaveBeenCalledTimes(2)
  })

  it('has a Web Mercator view that stops at max_zoom and cannot rotate', () => {
    const view = create().map.getView()
    expect(view.getProjection().getCode()).toBe('EPSG:3857')
    expect(view.getMinResolution()).toBe(smallest)
    view.setRotation(1)
    expect(view.getRotation()).toBe(0)
  })

  it('has only an attribution control, which cannot be closed', () => {
    const controls = create().map.getControls().getArray()
    expect(controls).toHaveLength(1)
    expect(controls[0]).toBeInstanceOf(Attribution)
    expect((controls[0] as Attribution).getCollapsible()).toBe(false)
  })

  it('has no interaction that rotates', () => {
    const interactions = create().map.getInteractions().getArray()
    expect(interactions.some((i) => i instanceof DragPan)).toBe(true)
    expect(interactions.some((i) => i instanceof DragRotate || i instanceof PinchRotate)).toBe(false)
  })

  it('fits the whole image, with room around it', () => {
    const imageMap = create()
    const { map, fitTop } = imageMap
    resize(imageMap, 1000, 500)
    fitTop()
    const [west, south, east, north] = map.getView().calculateExtent()
    const resolution = map.getView().getResolution()!
    // 40 pixels on each side, on the side that limits the zoom.
    expect(map.getSize()).toEqual([1000, 500])
    expect(south).toBeCloseTo(placement.extent[1] - 40 * resolution, 3)
    expect(north).toBeCloseTo(placement.extent[3] + 40 * resolution, 3)
    expect(west).toBeLessThan(placement.extent[0])
    expect(east).toBeGreaterThan(placement.extent[2])
    expect(east - west).toBeCloseTo(1000 * resolution, 3)
  })

  it('does not fit a very small image closer than max_zoom', () => {
    const imageMap = create({ extent: [13470000, 1666000, 13470002, 1666002] })
    const { map, fitTop } = imageMap
    resize(imageMap, 1000, 500)
    fitTop()
    expect(map.getView().getResolution()).toBe(smallest)
  })

  it('zooms by steps, between the whole world and max_zoom', () => {
    const imageMap = create()
    const { map, fitTop, zoomBy } = imageMap
    const view = map.getView()
    zoomBy(1) // Nothing to zoom before the first fit.
    expect(view.getResolution()).toBeUndefined()
    resize(imageMap, 1000, 500)
    fitTop()
    const start = view.getResolution()!
    zoomBy(1)
    expect(view.getResolution()).toBeCloseTo(start / 2, 9)
    zoomBy(-1)
    expect(view.getResolution()).toBeCloseTo(start, 9)
    zoomBy(-30)
    // The world in the 500 pixels of the height.
    expect(view.getResolution()).toBeCloseTo((2 * 20037508.342789244) / 500, 6)
    zoomBy(30)
    expect(view.getResolution()).toBe(smallest)
    zoomBy(-1)
    expect(view.getResolution()).toBeCloseTo(smallest * 2, 9)
  })

  it('can show the whole world on a phone', () => {
    const imageMap = create()
    const { map, fitTop, zoomBy } = imageMap
    resize(imageMap, 375, 600)
    fitTop()
    zoomBy(-30)
    expect(map.getView().getResolution()).toBeCloseTo((2 * 20037508.342789244) / 375, 6)
  })

  it('puts the basemap below the image', () => {
    const { map, imageSource, addBasemap } = create()
    const basemap = addBasemap(config)!
    const layers = map.getLayers().getArray() as TileLayer[]

    expect(layers.map((layer) => layer.getSource())).toEqual([basemap, imageSource])
    expect(basemap.getAttributions()!({} as never)).toEqual([config.basemap_attribution])
    expect(basemap.getTileGrid()!.getTileSize(0)).toEqual(256)
    expect(basemap.getTileGrid()!.getMaxZoom()).toBe(19)
    expect(basemap.getWrapX()).toBe(true)
  })

  it('loads the basemap with the recommended source', () => {
    expect(create().addBasemap(config)).toBeInstanceOf(ImageTileSource)
  })

  // The basemap picture of one tile, while it loads.
  function requestTile(basemap_url: string, z: number, x: number, y: number) {
    const imageMap = create()
    const source = imageMap.addBasemap({ ...config, basemap_url })!
    const projection = imageMap.map.getView().getProjection()
    return pictureFrom(() => source.getTile(z, x, y, 1, projection)!.load())
  }

  it.each([
    ['a plain template', config.basemap_url, 'https://tiles.example/13/6849/3755.png'],
    [
      'a range of subdomains',
      'https://{a-c}.tiles.example/{z}/{x}/{y}.png',
      'https://c.tiles.example/13/6849/3755.png',
    ],
    [
      'a y from the bottom',
      'https://tiles.example/{z}/{x}/{-y}.png',
      'https://tiles.example/13/6849/4436.png',
    ],
  ])('asks for a basemap tile with %s', (_, template, address) => {
    expect(requestTile(template, 13, 6849, 3755).getAttribute('src')).toBe(address)
  })

  it('repeats the basemap beyond the date line', () => {
    const picture = requestTile(config.basemap_url, 13, 6849 + 2 ** 13, 3755)
    expect(picture.getAttribute('src')).toBe('https://tiles.example/13/6849/3755.png')
  })

  it('asks without CORS, so that a server without its headers works', () => {
    expect(requestTile(config.basemap_url, 13, 6849, 3755).crossOrigin).toBeFalsy()
  })

  it('adds no basemap for an empty address', () => {
    const { map, addBasemap } = create()
    expect(addBasemap({ ...config, basemap_url: '' })).toBeNull()
    expect(map.getLayers().getLength()).toBe(1)
  })
})

describe('the vector basemap', () => {
  const style = 'https://vector.example/style'

  it('is below the images, and gives its tile sources', async () => {
    const tiles = new XYZ({ url: 'https://vector.example/{z}/{x}/{y}' })
    apply.mockImplementationOnce(async (group: LayerGroup) => {
      group.getLayers().extend([new TileLayer(), new TileLayer({ source: tiles })])
    })
    const { map, imageSource, addVectorBasemap } = create()

    expect(await addVectorBasemap(style)).toEqual([tiles])

    const [below, image] = map.getLayers().getArray()
    expect(below).toBeInstanceOf(LayerGroup)
    expect((image as TileLayer).getSource()).toBe(imageSource)
    expect(image.getZIndex()).toBeGreaterThan(below.getZIndex() ?? 0)
  })

  // The default of the library is a server of another company.
  it('loads no fonts, and gives each request a time limit', async () => {
    const timeout = vi.spyOn(AbortSignal, 'timeout')
    apply.mockResolvedValueOnce(undefined)
    await create().addVectorBasemap(style)

    const [, address, options] = apply.mock.lastCall!
    expect(address).toBe(style)
    expect(options.webfonts).toBe(false)
    expect(options.transformRequest('https://vector.example/1').url).toBe('https://vector.example/1')
    expect(timeout).toHaveBeenCalledExactlyOnceWith(10_000)
  })

  it('leaves nothing on the map when it fails, and can be asked again', async () => {
    const { map, addVectorBasemap } = create()
    apply.mockRejectedValueOnce(new Error('no'))
    await expect(addVectorBasemap(style)).rejects.toThrow('no')
    expect(map.getLayers().getLength()).toBe(1)

    apply.mockResolvedValueOnce(undefined)
    await addVectorBasemap(style)
    expect(map.getLayers().getLength()).toBe(2)
  })

  it('changes places with the raster basemap', async () => {
    const { map, addBasemap, addVectorBasemap, showBasemap } = create()
    showBasemap('vector') // Without any, nothing happens.
    addBasemap(config)
    apply.mockResolvedValueOnce(undefined)
    await addVectorBasemap(style)
    const visible = () => map.getLayers().getArray().map((layer) => layer.getVisible())

    showBasemap('vector')
    expect(visible()).toEqual([true, false, true]) // vector, raster, image
    showBasemap('raster')
    expect(visible()).toEqual([false, true, true])
  })
})

describe('the layers', () => {
  const tileLayers = ({ map }: LayerMap) => map.getLayers().getArray() as TileLayer[]
  // The map layer that draws a source.
  const layerOf = (layerMap: LayerMap, id: string) =>
    tileLayers(layerMap).find((l) => l.getSource() === layerMap.sourceOf(id))!
  const resolutionOf = (zoom: number) => 78271.51696402048 / 2 ** zoom
  // About 10 km east of the example.
  const east: Partial<Placed> = { extent: [13480000, 1663470.9, 13485000, 1668511.3] }

  // What the frame shows holds the whole extent.
  function expectInView({ map }: LayerMap, [west, south, right, north]: Placed['extent']) {
    const [viewWest, viewSouth, viewEast, viewNorth] = map.getView().calculateExtent()
    expect(viewWest).toBeLessThan(west)
    expect(viewSouth).toBeLessThan(south)
    expect(viewEast).toBeGreaterThan(right)
    expect(viewNorth).toBeGreaterThan(north)
  }

  it('puts the first layer on top, and all above the basemap that comes later', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const basemap = layerMap.addBasemap(config)!
    const below = tileLayers(layerMap).find((l) => (l.getSource() as unknown) === basemap)!
    const zIndex = (l: TileLayer) => l.getZIndex() ?? 0

    expect(tileLayers(layerMap)).toHaveLength(3)
    expect(zIndex(layerOf(layerMap, 'a'))).toBeGreaterThan(zIndex(layerOf(layerMap, 'b')))
    expect(zIndex(layerOf(layerMap, 'b'))).toBeGreaterThan(zIndex(below))
    expect(tileLayers(layerMap)[0]).toBe(below)
  })

  it('keeps the source of a layer for a new order and visibility, so no tile loads again', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const [a, b] = [layerMap.sourceOf('a')!, layerMap.sourceOf('b')!]
    const [drawnA, drawnB] = [layerOf(layerMap, 'a'), layerOf(layerMap, 'b')]
    expect(a).not.toBe(b)

    layerMap.setLayers([layer('b'), layer('a', {}, false)])

    expect(layerMap.sourceOf('a')).toBe(a)
    expect(layerMap.sourceOf('b')).toBe(b)
    expect(layerOf(layerMap, 'a')).toBe(drawnA)
    expect(layerOf(layerMap, 'b')).toBe(drawnB)
    expect(drawnB.getZIndex()).toBeGreaterThan(drawnA.getZIndex()!)
    expect([drawnA.getVisible(), drawnB.getVisible()]).toEqual([false, true])

    layerMap.setLayers([layer('a'), layer('b')])
    expect([drawnA.getVisible(), drawnB.getVisible()]).toEqual([true, true])
    expect(layerMap.sourceOf('a')).toBe(a)
  })

  it('gives the source of a layer a new tile address, and makes no new layer', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const source = layerMap.sourceOf('a')!
    const drawn = layerOf(layerMap, 'a')
    const setUrl = vi.spyOn(source, 'setUrl')
    const tiles = '/api/images/a/tiles/{z}/{x}/{y}?v=1&type=grey&band=1&min=0&max=10'

    layerMap.setLayers([layer('a'), layer('b')])
    expect(setUrl).not.toHaveBeenCalled()

    layerMap.setLayers([layer('a', { tiles }), layer('b')])
    layerMap.setLayers([layer('a', { tiles }), layer('b')])

    expect(setUrl).toHaveBeenCalledExactlyOnceWith(tiles)
    expect(source.getUrls()).toEqual([tiles])
    expect(layerMap.sourceOf('a')).toBe(source)
    expect(layerOf(layerMap, 'a')).toBe(drawn)
  })

  it('removes a layer and adds a new one', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const b = layerMap.sourceOf('b')

    layerMap.setLayers([layer('c'), layer('b')])

    expect(layerMap.sourceOf('a')).toBeUndefined()
    expect(layerMap.sourceOf('b')).toBe(b)
    expect(layerMap.sourceOf('c')).toBeInstanceOf(XYZ)
    expect(tileLayers(layerMap).map((l) => l.getSource())).toEqual([b, layerMap.sourceOf('c')])
  })

  it('stops at the largest max_zoom of all layers, also of hidden ones', () => {
    const layerMap = createEmpty()
    const smallestResolution = () => layerMap.map.getView().getMinResolution()
    expect(smallestResolution()).toBe(resolutionOf(19))
    layerMap.setLayers([layer('a'), layer('b', { max_zoom: 22 }, false)])
    expect(smallestResolution()).toBe(resolutionOf(22))
    layerMap.setLayers([layer('a')])
    expect(smallestResolution()).toBe(resolutionOf(15))
    layerMap.setLayers([])
    expect(smallestResolution()).toBe(resolutionOf(19))
  })

  it('keeps the centre and the zoom of the user when the limit changes', () => {
    const layerMap = createEmpty()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a')])
    layerMap.fitTop()
    layerMap.zoomBy(-2)
    const view = () => layerMap.map.getView()
    view().setCenter([13500000, 1700000])
    const resolution = view().getResolution()!

    layerMap.setLayers([layer('a'), layer('b', { max_zoom: 22 })])
    expect(view().getCenter()).toEqual([13500000, 1700000])
    expect(view().getResolution()).toBeCloseTo(resolution, 9)
    view().setRotation(1)
    expect(view().getRotation()).toBe(0)

    layerMap.zoomBy(30)
    expect(view().getResolution()).toBe(resolutionOf(22))
    // Closer than the new limit: the zoom goes back to it.
    layerMap.setLayers([layer('a')])
    expect(view().getCenter()).toEqual([13500000, 1700000])
    expect(view().getResolution()).toBe(resolutionOf(15))
  })

  it('fits the whole extent of one layer, also of a hidden one', () => {
    const layerMap = createEmpty()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a'), layer('b', east, false)])
    layerMap.fitLayer('b')
    expectInView(layerMap, east.extent!)
    const [west] = layerMap.map.getView().calculateExtent()
    expect(west).toBeGreaterThan(placement.extent[2])
  })

  it('fits the first visible layer', () => {
    const layerMap = createEmpty()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a', {}, false), layer('b', east), layer('c')])
    layerMap.fitTop()
    expectInView(layerMap, east.extent!)
    const [west] = layerMap.map.getView().calculateExtent()
    expect(west).toBeGreaterThan(placement.extent[2])
  })

  it('does not move the view without a visible layer, or for an unknown one', () => {
    const layerMap = createEmpty()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a')])
    layerMap.fitTop()
    const view = () => layerMap.map.getView()
    view().setCenter([13500000, 1700000])
    const resolution = view().getResolution()

    layerMap.setLayers([layer('a', {}, false)])
    layerMap.fitTop()
    layerMap.fitLayer('gone')
    layerMap.setLayers([])
    layerMap.fitTop()

    expect(view().getCenter()).toEqual([13500000, 1700000])
    expect(view().getResolution()).toBe(resolution)
  })

  // Coordinates in degrees without a CRS are read as metres.
  it('shows an image that is less than a metre wide, with tiles of zoom 32', () => {
    const extent: Placed['extent'] = [121, 14.6, 121.004, 14.604]
    const layerMap = createEmpty()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a', { extent, min_zoom: 24, max_zoom: 32 })])
    layerMap.fitLayer('a')
    const view = layerMap.map.getView()

    expect(view.getMinResolution()).toBe(resolutionOf(32))
    expectInView(layerMap, extent)
    // Not less than half of the 420 pixels of height that are free.
    expect((extent[3] - extent[1]) / view.getResolution()!).toBeGreaterThan(210)

    const source = layerMap.sourceOf('a')!
    const projection = view.getProjection()
    const coord = source.getTileGrid()!.getTileCoordForCoordAndZ([121.002, 14.602], 32)
    const [z, x, y] = coord
    expect(
      source.getTileUrlFunction()(
        source.getTileCoordForTileUrlFunction(coord, projection)!,
        1,
        projection,
      ),
    ).toBe(`/api/images/a/tiles/${z}/${x}/${y}?v=1`)
  })
})

describe('a basemap tile that never answers', () => {
  // jsdom loads no pictures and cannot draw. OpenLayers draws a blank picture
  // of one pixel for a failed tile.
  beforeEach(() => {
    vi.useFakeTimers()
    const blank = { fillRect() {} } as unknown as CanvasRenderingContext2D
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(
      (() => blank) as unknown as HTMLCanvasElement['getContext'],
    )
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  // The sources answer through promises. This lets them finish.
  const settle = () => vi.advanceTimersByTimeAsync(0)

  // One tile of the source, loading in a real tile queue with one place.
  function load(imageMap: LayerMap & { imageSource?: XYZ }, source: XYZ | ImageTileSource) {
    const projection = imageMap.map.getView().getProjection()
    const tile = source.getTile(13, 6849, 3755, 1, projection)!
    const events: string[] = []
    source.on('tileloadend', () => events.push('load'))
    source.on('tileloaderror', () => events.push('error'))
    const queue = new TileQueue(
      () => 0,
      () => {},
    )
    queue.enqueue([tile, '', [0, 0], 1])
    const picture = pictureFrom(() => queue.loadMoreTiles(1, 1))
    async function answer(event: 'load' | 'error') {
      Object.defineProperties(picture, {
        naturalWidth: { configurable: true, value: 256 },
        naturalHeight: { configurable: true, value: 256 },
      })
      picture.dispatchEvent(new Event(event))
      await settle()
    }
    return { tile, picture, events, queue, answer }
  }

  function loadBasemap() {
    const imageMap = create()
    return { imageMap, ...load(imageMap, imageMap.addBasemap(config)!) }
  }

  it('fails after 10 seconds and frees its place', async () => {
    const { tile, picture, events, queue } = loadBasemap()
    expect(picture.getAttribute('src')).toBe('https://tiles.example/13/6849/3755.png')
    await vi.advanceTimersByTimeAsync(9_999)
    expect(tile.getState()).toBe(TileState.LOADING)
    expect(events).toEqual([])
    expect(queue.getTilesLoading()).toBe(1)
    await vi.advanceTimersByTimeAsync(1)
    expect(tile.getState()).toBe(TileState.ERROR)
    expect(events).toEqual(['error'])
    expect(queue.getTilesLoading()).toBe(0)
    // The request is stopped.
    expect(picture.getAttribute('src')).toBe('')
  })

  it.each(['load', 'error'] as const)('takes a late %s without a new message', async (late) => {
    const { events, queue, answer } = loadBasemap()
    await vi.advanceTimersByTimeAsync(10_000)
    await answer(late)
    expect(events).toEqual(['error'])
    expect(queue.getTilesLoading()).toBe(0)
  })

  it.each([
    ['load', TileState.LOADED],
    ['error', TileState.ERROR],
  ] as const)('leaves no timer after an early %s', async (event, state) => {
    const { tile, picture, events, answer } = loadBasemap()
    await vi.advanceTimersByTimeAsync(9_000)
    await answer(event)
    expect(vi.getTimerCount()).toBe(0)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(picture.getAttribute('src')).not.toBe('')
    expect(tile.getState()).toBe(state)
    expect(events).toEqual([event])
  })

  // OpenLayers disposes a tile that leaves its cache. That aborts its signal.
  it('stops the request when the tile is disposed', async () => {
    const { tile, picture, events, queue, answer } = loadBasemap()
    await vi.advanceTimersByTimeAsync(1_000) // The map draws its first frames.
    tile.dispose()
    expect(picture.getAttribute('src')).toBe('')
    expect(vi.getTimerCount()).toBe(0)
    await settle()
    // The promise of the loader is settled: OpenLayers marks the tile as failed.
    expect(tile.getState()).toBe(TileState.ERROR)
    await answer('load')
    expect(events).toEqual([]) // No message for a tile that nobody wants.
    expect(queue.getTilesLoading()).toBe(0)
  })

  it('sets no limit for an image tile', () => {
    const imageMap = create()
    const { tile, events, queue } = load(imageMap, imageMap.imageSource)
    vi.advanceTimersByTime(600_000)
    expect(tile.getState()).toBe(TileState.LOADING)
    expect(events).toEqual([])
    expect(queue.getTilesLoading()).toBe(1)
  })

  it('throws nothing after the map is disposed', () => {
    const { imageMap } = loadBasemap()
    imageMap.map.setTarget(undefined)
    imageMap.map.dispose()
    expect(() => vi.runAllTimers()).not.toThrow()
  })

  it('cannot take every place: the map loads 64 tiles at a time', () => {
    const map = create().map as unknown as { maxTilesLoading_: number }
    expect(map.maxTilesLoading_).toBe(64)
  })
})

// With the real renderer of OpenLayers: the fix uses functions that are not in
// its documented API, so an upgrade can break it.
describe('the old tiles after a new display', () => {
  const [left, bottom, right, top] = placement.extent
  const here = [(left + right) / 2, (bottom + top) / 2]
  const there = [here[0] + 1500, here[1]]
  let asked: HTMLImageElement[] // pictures that are not loaded yet
  let painted: string[] // the addresses of the last frame

  beforeEach(() => {
    vi.useFakeTimers()
    asked = []
    painted = []
    // jsdom loads and draws no pictures.
    const src = Object.getOwnPropertyDescriptor(HTMLImageElement.prototype, 'src')!
    vi.spyOn(HTMLImageElement.prototype, 'src', 'set').mockImplementation(function (
      this: HTMLImageElement,
      address: string,
    ) {
      src.set!.call(this, address)
      asked.push(this)
    })
    vi.spyOn(HTMLImageElement.prototype, 'naturalWidth', 'get').mockReturnValue(512)
    vi.spyOn(HTMLImageElement.prototype, 'naturalHeight', 'get').mockReturnValue(512)
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function (
      this: HTMLCanvasElement,
    ) {
      const drawImage = (picture: HTMLImageElement) => painted.push(picture.src)
      return new Proxy({ canvas: this, drawImage } as object, {
        get: (target, name) => Reflect.get(target, name) ?? (() => {}),
      }) as never
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  // Moves the map, and returns which displays are drawn before a tile arrives.
  function moveTo({ map }: LayerMap, center: number[]) {
    map.getView().setCenter(center)
    return paint(map)
  }

  function paint(map: LayerMap['map']) {
    painted = []
    map.renderSync()
    return [...new Set(painted.map((address) => new URL(address).searchParams.get('type')))]
  }

  // Lets all tiles of the view arrive and fade in.
  function load({ map }: LayerMap) {
    map.renderSync()
    vi.advanceTimersByTime(50) // OpenLayers asks for tiles after a frame.
    asked.splice(0).forEach((picture) => picture.dispatchEvent(new Event('load')))
    vi.advanceTimersByTime(1000)
    return paint(map)
  }

  const display = (type: string) => [
    layer('a', { tiles: `/api/images/a/tiles/{z}/{x}/{y}?v=1&type=${type}` }),
  ]

  // Both places are seen with the old display, then the new one is applied.
  function applyNew() {
    const layerMap = createEmpty()
    layerMap.setLayers(display('old'))
    resize(layerMap, 400, 400)
    layerMap.map.getView().setResolution(smallest)
    moveTo(layerMap, there)
    expect(load(layerMap)).toEqual(['old'])
    moveTo(layerMap, here)
    expect(load(layerMap)).toEqual(['old'])
    layerMap.setLayers(display('new'))
    return layerMap
  }

  it('stay until the new tiles of the view are loaded', () => {
    const layerMap = applyNew()
    expect(paint(layerMap.map)).toEqual(['old'])
    expect(load(layerMap)).toEqual(['new'])
  })

  it('do not come back when the map moves', () => {
    const layerMap = applyNew()
    load(layerMap)
    expect(moveTo(layerMap, there)).not.toContain('old')
    expect(load(layerMap)).toEqual(['new'])
  })
})

describe('the rendering of a layer', () => {
  const filter = 'url("#rendering-b10-c20-g1.5-s50")'
  const layerOf = (layerMap: LayerMap, id: string) =>
    (layerMap.map.getLayers().getArray() as TileLayer[]).find(
      (l) => l.getSource() === layerMap.sourceOf(id),
    )!

  // jsdom draws nothing. So this fires what OpenLayers fires after it has drawn
  // a layer: a canvas inside the element of the layer. Returns that element.
  function draw(tileLayer: TileLayer, element = document.createElement('div')) {
    const canvas = element.appendChild(document.createElement('canvas'))
    const context = { canvas } as unknown as CanvasRenderingContext2D
    tileLayer.dispatchEvent(new RenderEvent('postrender', undefined, undefined, context))
    return element
  }

  // Neighbours with the same name share one element, and then one filter.
  it('gives each image layer its own class name, unlike the basemap', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    layerMap.addBasemap(config)
    const names = (layerMap.map.getLayers().getArray() as TileLayer[]).map((l) => l.getClassName())

    expect(new Set(names).size).toBe(3)
    for (const name of names) expect(name.split(' ')).toContain('ol-layer')
  })

  it('gives a layer that comes again a name of its own', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    layerMap.setLayers([layer('b')])
    layerMap.setLayers([layer('a'), layer('b')])
    expect(layerOf(layerMap, 'a').getClassName()).not.toBe(layerOf(layerMap, 'b').getClassName())
  })

  it('sets the opacity of one layer, and loads no tile again', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const source = layerMap.sourceOf('a')!
    const setUrl = vi.spyOn(source, 'setUrl')

    layerMap.setLayers([{ ...layer('a'), opacity: 0.4, filter }, layer('b')])

    expect(layerOf(layerMap, 'a').getOpacity()).toBe(0.4)
    expect(layerOf(layerMap, 'b').getOpacity()).toBe(1)
    expect(layerMap.sourceOf('a')).toBe(source)
    expect(setUrl).not.toHaveBeenCalled()
  })

  it('puts the filter on the element of its layer only, also in a new order', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([{ ...layer('a'), filter }, layer('b')])
    layerMap.addBasemap(config)
    const a = draw(layerOf(layerMap, 'a'))
    const b = draw(layerOf(layerMap, 'b'))
    expect(a.style.filter).toBe(filter)
    expect(b.style.filter).toBe('')

    layerMap.setLayers([layer('b'), { ...layer('a'), filter }])
    draw(layerOf(layerMap, 'a'), a)
    draw(layerOf(layerMap, 'b'), b)
    expect(a.style.filter).toBe(filter)
    expect(b.style.filter).toBe('')

    layerMap.setLayers([layer('b'), layer('a')])
    draw(layerOf(layerMap, 'a'), a)
    expect(a.style.filter).toBe('')
  })

  it('draws a layer again for a new filter only', () => {
    const layerMap = createEmpty()
    layerMap.setLayers([layer('a'), layer('b')])
    const changed = vi.spyOn(layerOf(layerMap, 'a'), 'changed')
    const other = vi.spyOn(layerOf(layerMap, 'b'), 'changed')

    layerMap.setLayers([{ ...layer('a'), filter }, layer('b')])
    expect(changed).toHaveBeenCalledTimes(1)
    layerMap.setLayers([{ ...layer('a'), filter }, layer('b')])
    expect(changed).toHaveBeenCalledTimes(1)
    layerMap.setLayers([layer('a'), layer('b')])
    expect(changed).toHaveBeenCalledTimes(2)
    expect(other).not.toHaveBeenCalled()
  })
})

// A square of about 100 m, inside the example image.
const square: Outline = [
  [13469000, 1666000],
  [13469100, 1666000],
  [13469100, 1666100],
  [13469000, 1666100],
]

// A map and its layer of the outlines, which is not in map.getLayers().
function createWithOutlines() {
  const setMap = vi.spyOn(Layer.prototype, 'setMap')
  const layerMap = createEmpty()
  const outlines = setMap.mock.contexts[0] as VectorLayer<VectorSource>
  setMap.mockRestore()
  return { layerMap, outlines }
}

describe('the outlines', () => {
  const styleOf = (outlines: VectorLayer<VectorSource>, id: number) => {
    const feature = outlines.getSource()!.getFeatureById(id)!
    return outlines.getStyleFunction()!(feature, 1) as Style[]
  }

  it('have a layer with a class name of its own', () => {
    const { layerMap, outlines } = createWithOutlines()
    layerMap.setLayers([layer('a'), layer('b')])
    layerMap.addBasemap(config)
    const others = (layerMap.map.getLayers().getArray() as TileLayer[]).map((l) => l.getClassName())

    expect(outlines.getClassName().split(' ')).toContain('ol-layer')
    expect(others).not.toContain(outlines.getClassName())
  })

  it('are above any number of image layers', () => {
    const { layerMap, outlines } = createWithOutlines()
    layerMap.setLayers(Array.from({ length: 200 }, (_, i) => layer(`l${i}`)))
    for (const other of layerMap.map.getLayers().getArray()) {
      expect(outlines.getZIndex()).toBeGreaterThan(other.getZIndex() ?? 0)
    }
  })

  it('are replaced, and each has its number as text', () => {
    const { layerMap, outlines } = createWithOutlines()
    const source = outlines.getSource()!
    layerMap.setParcels([
      { id: 1, outline: square },
      { id: 2, outline: square },
    ])
    expect(source.getFeatures()).toHaveLength(2)
    layerMap.setParcels([{ id: 3, outline: square }])

    expect(source.getFeatures().map((f) => f.getId())).toEqual([3])
    const ring = (source.getFeatureById(3)!.getGeometry() as Polygon).getCoordinates()
    expect(ring).toEqual([[...square, square[0]]])
    const texts = styleOf(outlines, 3).flatMap((style) => style.getText()?.getText() ?? [])
    expect(texts).toEqual(['3'])
    // A small parcel shows its number too.
    expect(styleOf(outlines, 3).some((style) => style.getText()?.getOverflow())).toBe(true)
  })

  it('have a dark edge below a light line', () => {
    const { layerMap, outlines } = createWithOutlines()
    layerMap.setParcels([{ id: 1, outline: square }])
    const [edge, line] = styleOf(outlines, 1).map((style) => style.getStroke()!)
    expect(edge.getWidth()!).toBeGreaterThan(line.getWidth()!)
    expect([edge.getColor(), line.getColor()]).toEqual(['#000', '#fff'])
  })

  it('can be fitted, with the padding of a layer', () => {
    const { layerMap } = createWithOutlines()
    resize(layerMap, 1000, 500)
    layerMap.setLayers([layer('a', { max_zoom: 22 })])
    layerMap.setParcels([{ id: 7, outline: square }])
    layerMap.fitLayer('a')
    layerMap.fitParcel(7)
    const view = layerMap.map.getView()
    const resolution = view.getResolution()!
    const [, south, , north] = view.calculateExtent()
    expect(south).toBeCloseTo(1666000 - 40 * resolution, 3)
    expect(north).toBeCloseTo(1666100 + 40 * resolution, 3)

    layerMap.fitLayer('a')
    const before = view.getResolution()
    layerMap.fitParcel(8)
    expect(view.getResolution()).toBe(before)
  })
})

// jsdom cannot draw. OpenLayers needs one drawn frame before it takes events
// or gives the pixel of a position.
function drawFrame(layerMap: LayerMap) {
  vi.stubGlobal('CanvasPattern', class {}) // both for the style of the sketch
  vi.stubGlobal('CanvasGradient', class {})
  vi.stubGlobal('createImageBitmap', () => new Promise(() => {}))
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function (
    this: HTMLCanvasElement,
  ) {
    const fake: ProxyHandler<object> = {
      get: (_, name) => {
        if (name === 'canvas') return this
        return name === 'measureText' ? () => ({ width: 0 }) : () => ({})
      },
      set: () => true,
    }
    return new Proxy({}, fake)
  } as unknown as HTMLCanvasElement['getContext'])
  const { map } = layerMap
  resize(layerMap, 1000, 500)
  map.getView().setCenter([13469000, 1666000])
  map.getView().setResolution(10)
  map.getViewport()!.getBoundingClientRect = () => new DOMRect(0, 0, 1000, 500)
  map.renderSync()
}

const drawsOf = ({ map }: LayerMap) =>
  map.getInteractions().getArray().filter((i) => i instanceof Draw)
const drawOf = (layerMap: LayerMap) => drawsOf(layerMap)[0]!

describe('a drawing', () => {
  afterEach(() => vi.restoreAllMocks())

  function create() {
    const made = createWithOutlines()
    drawFrame(made.layerMap)
    return made
  }

  // Draws a polygon with the methods of Draw.
  function drawCorners(layerMap: LayerMap, corners: Outline) {
    const draw = drawOf(layerMap)
    draw.appendCoordinates(corners)
    draw.finishDrawing()
  }

  // A square of 1,000 m on the ground near Manila. At 14.8 degrees north, one
  // degree is 110,657 m to the north and 107,650 m to the east.
  const [west, south, east, north] = [121, 14.8, 121 + 1000 / 107650, 14.8 + 1000 / 110657]
  const ground: Outline = [
    [west, south],
    [east, south],
    [east, north],
    [west, north],
  ].map((corner) => fromLonLat(corner) as [number, number])

  it('gives the open outline and its area on the ground', () => {
    const { layerMap } = create()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    drawCorners(layerMap, ground)

    expect(onDrawn).toHaveBeenCalledTimes(1)
    const [{ outline, area }] = onDrawn.mock.lastCall!
    expect(outline).toEqual(ground)
    expect(area).toBeGreaterThan(990_000)
    expect(area).toBeLessThan(1_010_000)
    expect(drawsOf(layerMap)).toHaveLength(0)
  })

  it('removes a corner that comes twice in a row', () => {
    const { layerMap } = create()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    const [a, b, c, d] = square
    drawCorners(layerMap, [a, a, b, c, c, d, a])

    expect(onDrawn.mock.lastCall![0].outline).toEqual(square)
  })

  it('goes on after fewer than 3 different corners', () => {
    const { layerMap, outlines } = create()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    const [a, b] = square
    drawCorners(layerMap, [a, a, b, b])

    expect(onDrawn).not.toHaveBeenCalled()
    expect(drawsOf(layerMap)).toHaveLength(1)
    expect(outlines.getSource()!.getFeatures()).toHaveLength(0)

    drawCorners(layerMap, square)
    expect(onDrawn).toHaveBeenCalledTimes(1)
  })

  it('counts different corners, also ones that are not next to each other', () => {
    const { layerMap } = create()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    const [a, b] = square
    drawCorners(layerMap, [a, b, a, b])

    expect(onDrawn).not.toHaveBeenCalled()
    expect(drawsOf(layerMap)).toHaveLength(1)
  })

  it('can end early, and then leaves nothing', () => {
    const { layerMap, outlines } = create()
    const onDrawn = vi.fn()
    const end = layerMap.startDrawing(onDrawn)
    const draw = drawOf(layerMap)
    draw.appendCoordinates(square)
    const sketch = draw.getOverlay().getSource()!
    expect(sketch.getFeatures().length).toBeGreaterThan(0)

    end()

    expect(drawsOf(layerMap)).toHaveLength(0)
    expect(sketch.getFeatures()).toHaveLength(0)
    expect(outlines.getSource()!.getFeatures()).toHaveLength(0)
    expect(onDrawn).not.toHaveBeenCalled()
    end() // Again does no harm.
  })

  it('has one interaction when it starts twice, and an old end does not end the new one', () => {
    const { layerMap } = create()
    const end = layerMap.startDrawing(vi.fn())
    layerMap.startDrawing(vi.fn())
    expect(drawsOf(layerMap)).toHaveLength(1)
    end()
    expect(drawsOf(layerMap)).toHaveLength(1)
  })
})

// The events of the mouse, so that OpenLayers itself makes its clicks and
// double-clicks from them.
describe('a drawing with the mouse', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  function createDrawn() {
    const made = createWithOutlines()
    drawFrame(made.layerMap)
    const zoom = vi.spyOn(made.layerMap.map.getView(), 'animate')
    return { ...made, zoom }
  }

  function click({ map }: LayerMap, x: number, y: number, pointerType = 'mouse') {
    for (const type of ['pointerdown', 'pointerup']) {
      const init = { bubbles: true, clientX: x, clientY: y, button: 0, pointerId: 1 }
      map.getViewport()!.dispatchEvent(new PointerEvent(type, { ...init, pointerType }))
    }
  }

  // Longer than the time of a double-click.
  const wait = () => vi.advanceTimersByTime(1000)

  function clickCorners(layerMap: LayerMap, pointerType = 'mouse') {
    for (const [x, y] of [
      [100, 100],
      [200, 100],
      [200, 200],
    ]) {
      click(layerMap, x, y, pointerType)
      wait()
    }
  }

  // The server takes 1,000 corners at most.
  it('takes 1,000 corners, and then ends the drawing', () => {
    const { layerMap } = createDrawn()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    // In rows, and farther apart than the distance that snaps to a corner.
    const corner = (i: number) => {
      const row = Math.floor(i / 50)
      const column = row % 2 ? 49 - (i % 50) : i % 50
      click(layerMap, 100 + 15 * column, 50 + 15 * row)
      wait()
    }
    for (let i = 0; i < 999; i++) corner(i)
    expect(onDrawn).not.toHaveBeenCalled()

    corner(999)

    expect(onDrawn).toHaveBeenCalledTimes(1)
    expect(onDrawn.mock.lastCall![0].outline).toHaveLength(1000)
    expect(drawsOf(layerMap)).toHaveLength(0)
  }, 60_000)

  it.each([
    ['a double-click on a new corner', [100, 200], 4, 'mouse'],
    ['a double-click on the first corner', [100, 100], 3, 'mouse'],
    ['a double tap on a new corner', [100, 200], 4, 'touch'],
    ['a double tap on the first corner', [100, 100], 3, 'touch'],
  ] as const)('finishes with %s, which does not zoom', (_, [x, y], corners, pointerType) => {
    const { layerMap, zoom } = createDrawn()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    clickCorners(layerMap, pointerType)

    click(layerMap, x, y, pointerType)
    click(layerMap, x, y, pointerType)
    wait()

    expect(onDrawn).toHaveBeenCalledTimes(1)
    expect(onDrawn.mock.lastCall![0].outline).toHaveLength(corners)
    expect(drawsOf(layerMap)).toHaveLength(0)
    expect(zoom).not.toHaveBeenCalled()

    // A later double-click zooms as before.
    expect(
      layerMap.map.getInteractions().getArray().find((i) => i instanceof DoubleClickZoom),
    ).toBeDefined()
    click(layerMap, 300, 300)
    click(layerMap, 300, 300)
    expect(zoom).toHaveBeenCalledTimes(1)
  })

  it('does not zoom for a double-click while it goes on', () => {
    const { layerMap, zoom } = createDrawn()
    layerMap.startDrawing(vi.fn())
    click(layerMap, 100, 100)
    click(layerMap, 100, 100)
    wait()

    expect(zoom).not.toHaveBeenCalled()
    expect(drawsOf(layerMap)).toHaveLength(1)
  })

  // The design says: click the corners. A drag with Shift draws nothing.
  it('does not draw by hand with Shift and a drag', () => {
    const { layerMap } = createDrawn()
    const onDrawn = vi.fn()
    layerMap.startDrawing(onDrawn)
    const viewport = layerMap.map.getViewport()!
    const send = (type: string, x: number, y: number) =>
      viewport.dispatchEvent(
        new PointerEvent(type, {
          bubbles: true,
          clientX: x,
          clientY: y,
          button: 0,
          buttons: type === 'pointerup' ? 0 : 1,
          pointerId: 1,
          pointerType: 'mouse',
          shiftKey: true,
        }),
      )

    send('pointerdown', 100, 100)
    for (const [x, y] of [
      [200, 100],
      [200, 200],
      [100, 200],
    ]) {
      send('pointermove', x, y)
    }
    send('pointerup', 100, 200)
    wait()

    expect(onDrawn).not.toHaveBeenCalled()
    const sketch = drawOf(layerMap).getOverlay().getSource()!
    const lines = sketch.getFeatures().filter((f) => f.getGeometry()!.getType() !== 'Point')
    expect(lines).toEqual([])
  })

  // The filter of an image layer is on its element, so the outlines need another one.
  it('draws the outlines in an element of their own, above the image and the basemap', () => {
    const { layerMap } = createDrawn()
    const { map } = layerMap
    layerMap.setLayers([{ ...layer('a'), filter: 'grayscale(1)', opacity: 0.5 }])
    layerMap.addBasemap(config)
    layerMap.setParcels([{ id: 1, outline: square }])
    map.renderSync()

    const elements = [...map.getViewport()!.querySelector('.ol-layers')!.children] as HTMLElement[]
    const top = elements.at(-1)!
    expect(top.className).toContain('outline-layer')
    expect(top.style.filter).toBe('')
    expect(top.style.opacity).toBe('')
    // The filtered image is in an element below.
    expect(elements.slice(0, -1).map((element) => element.style.filter)).toContain('grayscale(1)')
  })
})

describe('the pictures of the parcels', () => {
  const address = (text: string) => `data:image/png;base64,${text}`
  const picture = (id: number, data = `p${id}`, west = 13469000, pixels = data): Picture => ({
    id,
    url: address(data),
    pixels,
    extent: [west, 1666000, west + 100, 1666100],
  })

  type Pictures = ImageLayer<ImageStatic>

  // The layers are not in map.getLayers(). So watch which are given a map.
  function createWithPictures(create = createEmpty) {
    const setMap = vi.spyOn(Layer.prototype, 'setMap')
    const layerMap = create()
    const outlines = setMap.mock.contexts[0] as VectorLayer<VectorSource>
    // Those that are on the map now, in the order of their arrival.
    const shown = () => {
      const on = new Set<Layer>()
      setMap.mock.calls.forEach(([map], i) => {
        const layer = setMap.mock.contexts[i] as Layer
        if (map) on.add(layer)
        else on.delete(layer)
      })
      on.delete(outlines)
      return [...on] as Pictures[]
    }
    return { layerMap, outlines, shown }
  }

  it('has one picture for each parcel, at its place, without smoothing', () => {
    const { layerMap, shown } = createWithPictures()
    layerMap.setPictures([picture(1), picture(2, 'p2', 13470000)], 0.7)

    const sources = shown().map((layer) => layer.getSource()!)
    expect(sources.map((source) => source.getUrl())).toEqual([address('p1'), address('p2')])
    expect(sources[1].getImageExtent()).toEqual([13470000, 1666000, 13470100, 1666100])
    expect(sources.map((source) => source.getInterpolate())).toEqual([false, false])
    expect(shown().map((layer) => layer.getOpacity())).toEqual([0.7, 0.7])
    // They are not image layers or basemaps.
    expect(layerMap.map.getLayers().getLength()).toBe(0)
  })

  it('are above all image layers and below the outlines, with a class name of their own', () => {
    const { layerMap, outlines, shown } = createWithPictures()
    layerMap.setLayers(Array.from({ length: 200 }, (_, i) => layer(`l${i}`)))
    layerMap.addBasemap(config)
    layerMap.setPictures([picture(1)], 1)

    const [parcel] = shown()
    const others = layerMap.map.getLayers().getArray() as TileLayer[]
    for (const other of others) {
      expect(parcel.getZIndex()).toBeGreaterThan(other.getZIndex() ?? 0)
    }
    expect(parcel.getZIndex()).toBeLessThan(outlines.getZIndex()!)
    expect(parcel.getClassName().split(' ')).toContain('ol-layer')
    expect(others.map((l) => l.getClassName())).not.toContain(parcel.getClassName())
    expect(outlines.getClassName()).not.toBe(parcel.getClassName())
  })

  it('keeps the pictures for a new opacity and for another parcel', () => {
    const { layerMap, shown } = createWithPictures()
    layerMap.setPictures([picture(1)], 0.7)
    const [first] = shown()
    const source = first.getSource()

    layerMap.setPictures([picture(1)], 0.2)
    expect(shown()).toEqual([first])
    expect(first.getSource()).toBe(source)
    expect(first.getOpacity()).toBe(0.2)

    layerMap.setPictures([picture(1), picture(2)], 0.2)
    expect(shown()).toHaveLength(2)
    expect(shown()[0]).toBe(first)
    expect(first.getSource()).toBe(source)
  })

  it.each([
    ['address', picture(1, 'other')],
    // The same colours can be at another place, in another image.
    ['place', picture(1, 'p1', 13470000)],
  ])('replaces a picture that has another %s', (_, next) => {
    const { layerMap, shown } = createWithPictures()
    layerMap.setPictures([picture(1)], 1)
    const [first] = shown()

    layerMap.setPictures([next], 1)

    expect(shown()).toHaveLength(1)
    expect(shown()[0]).not.toBe(first)
    expect(shown()[0].getSource()!.getUrl()).toBe(next.url)
    expect(shown()[0].getSource()!.getImageExtent()).toEqual(next.extent)
  })

  it('takes the picture of a removed parcel away', () => {
    const { layerMap, shown } = createWithPictures()
    layerMap.setPictures([picture(1), picture(2)], 1)

    layerMap.setPictures([picture(2)], 1)
    expect(shown().map((l) => l.getSource()!.getUrl())).toEqual([address('p2')])
    layerMap.setPictures([], 1)
    expect(shown()).toEqual([])
  })

  describe('when drawn', () => {
    interface Painted {
      address: string
      smooth: boolean
      opacity: number
    }
    let asked: HTMLImageElement[] // pictures that are not loaded yet
    let painted: Painted[] // of the last frame

    beforeEach(() => {
      asked = []
      painted = []
      // jsdom loads and draws no pictures.
      const src = Object.getOwnPropertyDescriptor(HTMLImageElement.prototype, 'src')!
      vi.spyOn(HTMLImageElement.prototype, 'src', 'set').mockImplementation(function (
        this: HTMLImageElement,
        address: string,
      ) {
        src.set!.call(this, address)
        asked.push(this)
      })
      vi.spyOn(HTMLImageElement.prototype, 'width', 'get').mockReturnValue(10)
      vi.spyOn(HTMLImageElement.prototype, 'height', 'get').mockReturnValue(10)
    })

    afterEach(() => vi.restoreAllMocks())

    function createDrawn() {
      const made = createWithPictures()
      drawFrame(made.layerMap)
      vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function (
        this: HTMLCanvasElement,
      ) {
        const context = {
          canvas: this,
          imageSmoothingEnabled: true,
          globalAlpha: 1,
          measureText: () => ({ width: 0 }),
          drawImage(image: HTMLImageElement) {
            painted.push({
              address: image.src,
              smooth: context.imageSmoothingEnabled,
              opacity: context.globalAlpha,
            })
          },
        }
        return new Proxy(context as object, {
          get: (target, name) => Reflect.get(target, name) ?? (() => ({})),
        }) as never
      } as HTMLCanvasElement['getContext'])
      return made
    }

    // Lets the pictures arrive, and draws a frame.
    async function load({ map }: LayerMap) {
      map.renderSync()
      asked.splice(0).forEach((image) => image.dispatchEvent(new Event('load')))
      await new Promise((resolve) => setTimeout(resolve))
      painted = []
      map.renderSync()
    }

    const elements = ({ map }: LayerMap) =>
      [...map.getViewport()!.querySelector('.ol-layers')!.children] as HTMLElement[]
    const pictures = () => painted.filter(({ address }) => address.startsWith('data:'))

    it('is between the image and the outlines, and takes no filter of an image', async () => {
      const { layerMap } = createDrawn()
      layerMap.setLayers([{ ...layer('a'), filter: 'grayscale(1)', opacity: 0.5 }])
      layerMap.setParcels([{ id: 1, outline: square }])
      layerMap.setPictures([picture(1), picture(2, 'p2', 13469200)], 0.7)

      await load(layerMap)

      const shown = elements(layerMap)
      expect(shown.map((element) => element.className)).toEqual([
        expect.stringContaining('image-layer-'),
        'ol-layer parcel-colours',
        expect.stringContaining('outline-layer'),
      ])
      expect(shown[0].style.filter).toBe('grayscale(1)')
      expect(shown[1].style.filter).toBe('')
      expect(shown[1].style.opacity).toBe('')
      expect(pictures()).toEqual([
        { address: address('p1'), smooth: false, opacity: 0.7 },
        { address: address('p2'), smooth: false, opacity: 0.7 },
      ])
    })

    it('has a new opacity without loading again', async () => {
      const { layerMap } = createDrawn()
      layerMap.setPictures([picture(1)], 0.7)
      await load(layerMap)

      layerMap.setPictures([picture(1)], 0.2)
      painted = []
      layerMap.map.renderSync()

      expect(asked).toEqual([])
      expect(pictures()).toEqual([{ address: address('p1'), smooth: false, opacity: 0.2 }])
    })

    // The frame that the map asks for itself. renderSync would hide that it asks
    // for none.
    async function nextFrame() {
      painted = []
      await new Promise((resolve) => requestAnimationFrame(resolve))
      await new Promise((resolve) => setTimeout(resolve))
    }

    it('draws a new opacity by itself, and nothing for the same one', async () => {
      const { layerMap } = createDrawn()
      layerMap.setPictures([picture(1), picture(2, 'p2', 13469200)], 0.7)
      await load(layerMap)

      layerMap.setPictures([picture(1), picture(2, 'p2', 13469200)], 0.2)
      await nextFrame()
      expect(pictures().map(({ opacity }) => opacity)).toEqual([0.2, 0.2])

      layerMap.setPictures([picture(1), picture(2, 'p2', 13469200)], 0.2)
      await nextFrame()
      expect(painted).toEqual([])
      expect(asked).toEqual([])
    })

    // Picture 1 with other colours: the same pixels at the same place.
    const coloured = (data: string) => picture(1, data, 13469000, 'p1')
    const addresses = () => asked.map((image) => image.src)
    const shownNow = ({ map }: LayerMap) => {
      painted = []
      map.renderSync()
      return pictures().map((picture) => picture.address)
    }
    // Ends the loading of the pictures. It draws no frame.
    async function arrive(type = 'load') {
      painted = []
      asked.splice(0).forEach((image) => image.dispatchEvent(new Event(type)))
      await new Promise((resolve) => setTimeout(resolve))
    }

    async function withPicture() {
      const made = createDrawn()
      made.layerMap.setPictures([picture(1)], 0.7)
      await load(made.layerMap)
      return made
    }

    it('keeps the old picture until the recoloured one is loaded', async () => {
      const { layerMap, shown } = await withPicture()
      const [layer] = shown()

      layerMap.setPictures([coloured('c1')], 0.7)
      expect(addresses()).toEqual([address('c1')])
      expect(shownNow(layerMap)).toEqual([address('p1')])

      await arrive()
      await new Promise((resolve) => requestAnimationFrame(resolve))
      expect(pictures().map((picture) => picture.address)).toEqual([address('c1')])
      expect(shown()).toEqual([layer])
      expect(shownNow(layerMap)).toEqual([address('c1')])
    })

    it('makes only the newest colour wait', async () => {
      const { layerMap } = await withPicture()

      for (const data of ['c1', 'c2', 'c3']) layerMap.setPictures([coloured(data)], 0.7)
      expect(addresses()).toEqual([address('c1')])

      await arrive()
      expect(addresses()).toEqual([address('c3')])
      expect(shownNow(layerMap)).toEqual([address('c1')])
      await arrive()
      expect(addresses()).toEqual([])
      expect(shownNow(layerMap)).toEqual([address('c3')])
    })

    it('loads nothing more when the newest colour is the loading one again', async () => {
      const { layerMap } = await withPicture()
      for (const data of ['c1', 'c2', 'c1']) layerMap.setPictures([coloured(data)], 0.7)

      await arrive()

      expect(addresses()).toEqual([])
      expect(shownNow(layerMap)).toEqual([address('c1')])
    })

    it('shows no colour that was left again while it loaded', async () => {
      const { layerMap } = await withPicture()
      layerMap.setPictures([coloured('c1')], 0.7)
      layerMap.setPictures([picture(1)], 0.7)

      await arrive()

      expect(addresses()).toEqual([])
      expect(shownNow(layerMap)).toEqual([address('p1')])
    })

    it('does not bring back a parcel that went while its picture loaded', async () => {
      const { layerMap, shown } = await withPicture()
      layerMap.setPictures([coloured('c1')], 0.7)
      layerMap.setPictures([coloured('c2')], 0.7)

      layerMap.setPictures([], 0.7)
      await arrive()

      expect(shown()).toEqual([])
      expect(addresses()).toEqual([])
      expect(shownNow(layerMap)).toEqual([])
    })

    it('does not keep the picture of other pixels while the new one loads', async () => {
      const { layerMap } = await withPicture()
      layerMap.setPictures([coloured('c1')], 0.7)

      layerMap.setPictures([picture(1, 'other')], 0.7)
      expect(shownNow(layerMap)).toEqual([])
      await arrive()
      expect(shownNow(layerMap)).toEqual([address('other')])
    })

    it('gives a new opacity to a waiting picture too', async () => {
      const { layerMap } = await withPicture()
      layerMap.setPictures([coloured('c1')], 0.7)

      layerMap.setPictures([coloured('c1')], 0.2)
      await nextFrame()
      expect(pictures()).toEqual([{ address: address('p1'), smooth: false, opacity: 0.2 }])

      await arrive()
      await nextFrame()
      expect(shownNow(layerMap)).toEqual([address('c1')])
      expect(pictures()[0].opacity).toBe(0.2)
    })

    it('keeps the old picture when the new one fails, and goes on', async () => {
      vi.spyOn(console, 'error').mockImplementation(() => {})
      const { layerMap } = await withPicture()

      layerMap.setPictures([coloured('c1')], 0.7)
      await arrive('error')
      expect(addresses()).toEqual([])
      expect(shownNow(layerMap)).toEqual([address('p1')])

      layerMap.setPictures([coloured('c2')], 0.7)
      layerMap.setPictures([coloured('c3')], 0.7)
      await arrive('error')
      expect(addresses()).toEqual([address('c3')])
      await arrive()
      expect(shownNow(layerMap)).toEqual([address('c3')])
    })

    it('is not drawn after it is removed', async () => {
      const { layerMap } = createDrawn()
      layerMap.setPictures([picture(1)], 1)
      await load(layerMap)
      expect(pictures()).toHaveLength(1)

      layerMap.setPictures([], 1)
      painted = []
      layerMap.map.renderSync()

      expect(pictures()).toEqual([])
    })

    // A new largest zoom needs a new view.
    it('is still drawn after the view is replaced', async () => {
      const { layerMap } = createDrawn()
      layerMap.setPictures([picture(1)], 1)
      await load(layerMap)
      const view = layerMap.map.getView()

      layerMap.setLayers([layer('a', { max_zoom: 16 })])
      expect(layerMap.map.getView()).not.toBe(view)
      painted = []
      layerMap.map.renderSync()

      expect(pictures()).toHaveLength(1)
    })
  })
})
