import Attribution from 'ol/control/Attribution.js'
import DragPan from 'ol/interaction/DragPan.js'
import DragRotate from 'ol/interaction/DragRotate.js'
import PinchRotate from 'ol/interaction/PinchRotate.js'
import LayerGroup from 'ol/layer/Group.js'
import TileLayer from 'ol/layer/Tile.js'
import type { Projection } from 'ol/proj.js'
import RenderEvent from 'ol/render/Event.js'
import ImageTileSource from 'ol/source/ImageTile.js'
import XYZ from 'ol/source/XYZ.js'
import TileQueue from 'ol/TileQueue.js'
import TileState from 'ol/TileState.js'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Placed } from '../../shared/api.ts'
import { createLayerMap, imageTileGrid, type LayerMap, type MapLayer } from './mapSetup.ts'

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
