import Attribution from 'ol/control/Attribution.js'
import DragPan from 'ol/interaction/DragPan.js'
import DragRotate from 'ol/interaction/DragRotate.js'
import PinchRotate from 'ol/interaction/PinchRotate.js'
import type TileLayer from 'ol/layer/Tile.js'
import type { Projection } from 'ol/proj.js'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Placed } from './api.ts'
import { createImageMap, imageTileGrid, type ImageMap } from './mapSetup.ts'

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

let made: ImageMap[] = []

beforeEach(() => vi.stubGlobal('ResizeObserver', FakeResizeObserver))

afterEach(() => {
  made.forEach(({ map }) => map.dispose())
  made = []
  document.body.replaceChildren()
  vi.unstubAllGlobals()
})

// jsdom has no layout. So give the frame a size and let OpenLayers read it.
function resize({ map }: ImageMap, width: number, height: number) {
  const target = map.getTargetElement()!
  target.style.cssText = 'padding: 0; border: 0 solid'
  Object.defineProperties(target, {
    offsetWidth: { configurable: true, value: width },
    offsetHeight: { configurable: true, value: height },
  })
  map.updateSize()
}

function create(more: Partial<Placed> = {}) {
  // In the page, so that jsdom gives it a computed style.
  const target = document.body.appendChild(document.createElement('div'))
  const imageMap = createImageMap(target, { ...placement, ...more })
  made.push(imageMap)
  return imageMap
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

describe('createImageMap', () => {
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
    const { map, fit } = imageMap
    resize(imageMap, 1000, 500)
    fit()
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
    const { map, fit } = imageMap
    resize(imageMap, 1000, 500)
    fit()
    expect(map.getView().getResolution()).toBe(smallest)
  })

  it('zooms by steps, between the whole world and max_zoom', () => {
    const imageMap = create()
    const { map, fit, zoomBy } = imageMap
    const view = map.getView()
    zoomBy(1) // Nothing to zoom before the first fit.
    expect(view.getResolution()).toBeUndefined()
    resize(imageMap, 1000, 500)
    fit()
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
    const { map, fit, zoomBy } = imageMap
    resize(imageMap, 375, 600)
    fit()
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
    expect(basemap.getUrls()).toEqual([config.basemap_url])
    expect(basemap.getWrapX()).toBe(true)
  })

  it('adds no basemap for an empty address', () => {
    const { map, addBasemap } = create()
    expect(addBasemap({ ...config, basemap_url: '' })).toBeNull()
    expect(map.getLayers().getLength()).toBe(1)
  })
})
