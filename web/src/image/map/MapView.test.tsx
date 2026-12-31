import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import Draw from 'ol/interaction/Draw.js'
import type ImageTileSource from 'ol/source/ImageTile.js'
import XYZ from 'ol/source/XYZ.js'
import { Fragment, StrictMode, type ComponentProps } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { Placed } from '../../shared/api.ts'
import MapView, { type ZoomRequest } from './MapView.tsx'
import type { Drawn, LayerMap, MapLayer, Parcel, Picture } from './mapSetup.ts'

const basemapText = 'The basemap could not be loaded.'
const imageText = 'Some parts of the image could not be loaded.'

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

function layer(id: string, visible = true): MapLayer {
  return {
    id,
    placement: { ...placement, tiles: `/api/images/${id}/tiles/{z}/{x}/{y}?v=1` },
    visible,
    opacity: 1,
  }
}

// One image, and the request to zoom to it.
const one = [layer('abc')]
const toOne: ZoomRequest = { id: 'abc' }

const config = {
  basemap_url: 'https://tiles.example/{z}/{x}/{y}.png',
  basemap_attribution: 'Example',
  basemap_vector_url: 'https://vector.example/style',
}

// The real maps, so that the tests can reach them and their sources.
interface Made {
  imageMap: LayerMap
  basemap: ImageTileSource | null
  addVector: Mock<LayerMap['addVectorBasemap']>
  showBasemap: Mock<LayerMap['showBasemap']>
  fitLayer: Mock<LayerMap['fitLayer']>
  fitTop: Mock<LayerMap['fitTop']>
  zoomBy: Mock<LayerMap['zoomBy']>
  dispose: Mock<() => void>
  setParcels: Mock<LayerMap['setParcels']>
  fitParcel: Mock<LayerMap['fitParcel']>
  setPictures: Mock<LayerMap['setPictures']>
  startDrawing: Mock<LayerMap['startDrawing']>
}
const made = vi.hoisted(() => ({
  maps: [] as unknown[],
  addVector: (() => Promise.resolve([])) as () => Promise<never[]>,
  // The size of the frame when the map is made. jsdom has none by itself.
  size: null as [number, number] | null,
}))
const maps = () => made.maps as Made[]
const last = () => maps()[maps().length - 1]

vi.mock('./mapSetup.ts', async (importOriginal) => {
  const real = await importOriginal<typeof import('./mapSetup.ts')>()
  return {
    ...real,
    createLayerMap(target: HTMLElement) {
      const imageMap = real.createLayerMap(target)
      const item: Made = {
        imageMap,
        basemap: null,
        addVector: vi.spyOn(imageMap, 'addVectorBasemap').mockImplementation(made.addVector),
        showBasemap: vi.spyOn(imageMap, 'showBasemap'),
        fitLayer: vi.spyOn(imageMap, 'fitLayer'),
        fitTop: vi.spyOn(imageMap, 'fitTop'),
        zoomBy: vi.spyOn(imageMap, 'zoomBy'),
        dispose: vi.spyOn(imageMap.map as unknown as { dispose(): void }, 'dispose'),
        setParcels: vi.spyOn(imageMap, 'setParcels'),
        fitParcel: vi.spyOn(imageMap, 'fitParcel'),
        setPictures: vi.spyOn(imageMap, 'setPictures'),
        startDrawing: vi.spyOn(imageMap, 'startDrawing'),
      }
      const add = imageMap.addBasemap
      imageMap.addBasemap = (settings) => (item.basemap = add(settings))
      // jsdom cannot draw: see beforeEach. A new size draws without a frame.
      vi.spyOn(imageMap.map, 'renderSync').mockImplementation(() => {})
      if (made.size) resize(imageMap, ...made.size)
      made.maps.push(item)
      return imageMap
    },
  }
})

// jsdom has no layout. So give the frame a size and let OpenLayers read it.
function resize({ map }: LayerMap, width: number, height: number) {
  const target = map.getTargetElement()!
  target.style.cssText = 'padding: 0; border: 0 solid'
  Object.defineProperties(target, {
    offsetWidth: { configurable: true, value: width },
    offsetHeight: { configurable: true, value: height },
  })
  act(() => map.updateSize())
}

// jsdom has no ResizeObserver.
class FakeResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

// jsdom loads no pictures. So the test ends the loading of one tile itself.
async function endTile(source: XYZ | ImageTileSource, event: 'load' | 'error') {
  // The sources answer through promises, so act must wait.
  await act(async () => {
    const picture = requestTile(source)
    Object.defineProperties(picture, {
      naturalWidth: { value: 512 },
      naturalHeight: { value: 512 },
    })
    picture.dispatchEvent(new Event(event))
  })
}

// Starts the loading of one tile and returns its picture.
function requestTile(source: XYZ | ImageTileSource): HTMLImageElement {
  const projection = last().imageMap.map.getView().getProjection()
  const set = vi.spyOn(HTMLImageElement.prototype, 'src', 'set')
  source.getTile(13, 6849, 3755, 1, projection)!.load()
  const picture = set.mock.contexts.at(-1) as HTMLImageElement
  set.mockRestore()
  return picture
}

let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  made.maps = []
  made.size = null
  fetchMock = vi.fn<typeof fetch>(async () => Response.json(config))
  vi.stubGlobal('fetch', fetchMock)
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  // jsdom cannot draw. OpenLayers draws the map in an animation frame, so no
  // frame ever comes. It also draws a blank picture of one pixel for a failed
  // tile, without a frame. Its other canvases stay without a context.
  vi.stubGlobal('requestAnimationFrame', () => 0)
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function (
    this: HTMLCanvasElement,
  ) {
    const blank = { canvas: this, fillRect() {} } as unknown as CanvasRenderingContext2D
    return this.width === 1 ? blank : null
  } as HTMLCanvasElement['getContext'])
})

afterEach(() => {
  cleanup()
  localStorage.clear()
  made.addVector = () => Promise.resolve([])
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// Waits until the answer for the settings is used.
async function show(layers = one, zoom: ZoomRequest | null = toOne) {
  const view = render(<MapView layers={layers} zoom={zoom} />)
  await act(async () => {})
  return view
}

const source = (id = 'abc') => last().imageMap.sourceOf(id)!
const fitButton = () => screen.getByRole('button', { name: 'Fit' })

describe('MapView', () => {
  it('has buttons to zoom and to fit', async () => {
    await show()
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Zoom in' }))
    expect(last().zoomBy).toHaveBeenLastCalledWith(1)
    await user.click(screen.getByRole('button', { name: 'Zoom out' }))
    expect(last().zoomBy).toHaveBeenLastCalledWith(-1)
    expect(last().fitTop).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Fit' }))
    expect(last().fitTop).toHaveBeenCalledTimes(1)
  })

  it('fits the image when the frame first has a size, and only then', async () => {
    await show()
    const { imageMap, fitLayer } = last()
    resize(imageMap, 0, 0)
    resize(imageMap, 1000, 0)
    expect(fitLayer).not.toHaveBeenCalled()
    resize(imageMap, 1000, 500)
    expect(fitLayer).toHaveBeenCalledExactlyOnceWith('abc')
    expect(imageMap.map.getView().getCenter()).toBeDefined()
    resize(imageMap, 600, 400)
    expect(fitLayer).toHaveBeenCalledTimes(1)
  })

  it('fits at once when the frame already has a size', async () => {
    made.size = [1000, 500]
    await show()
    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('abc')
    resize(last().imageMap, 600, 400)
    expect(last().fitLayer).toHaveBeenCalledTimes(1)
  })

  it('takes the basemap from the settings of the server', async () => {
    await show()
    expect(fetchMock).toHaveBeenCalledWith('/api/config', expect.anything())
    expect(requestTile(last().basemap!).getAttribute('src')).toBe(
      'https://tiles.example/13/6849/3755.png',
    )
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says when the basemap fails, until a later tile of it loads', async () => {
    await show()
    const { basemap } = last()
    await endTile(basemap!, 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    await endTile(source(), 'load')
    expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    await endTile(basemap!, 'load')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says when image tiles fail, until a later one loads', async () => {
    await show()
    const { basemap } = last()
    await endTile(source(), 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(basemap!, 'load')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(source(), 'load')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows the image without a basemap when the settings fail', async () => {
    fetchMock.mockResolvedValue(Response.json({}, { status: 500 }))
    await show()
    expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    const layers = last().imageMap.map.getLayers()
    expect(layers.getLength()).toBe(1)
    expect(last().basemap).toBeNull()
  })

  it('has no basemap and no message for an empty address', async () => {
    fetchMock.mockResolvedValue(Response.json({ ...config, basemap_url: '' }))
    await show()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(last().imageMap.map.getLayers().getLength()).toBe(1)
  })

  describe('the button for the basemap', () => {
    const toVector = () => screen.getByRole('button', { name: 'Show the vector map' })
    const toRaster = () => screen.getByRole('button', { name: 'Show the raster map' })

    it('changes between raster and vector, and loads each one once', async () => {
      const user = userEvent.setup()
      await show()
      const { addVector, showBasemap, basemap } = last()
      expect(basemap).not.toBeNull()
      // Its provider learns nothing before the press.
      expect(addVector).not.toHaveBeenCalled()

      await user.click(toVector())
      expect(addVector).toHaveBeenCalledExactlyOnceWith('https://vector.example/style')
      expect(showBasemap).toHaveBeenLastCalledWith('vector')
      await user.click(toRaster())
      expect(showBasemap).toHaveBeenLastCalledWith('raster')
      expect(last().basemap).toBe(basemap)
      await user.click(toVector())
      expect(addVector).toHaveBeenCalledTimes(1)
    })

    it('is remembered for the next map, which does not load the other one', async () => {
      const user = userEvent.setup()
      const view = await show()
      await user.click(toVector())
      view.unmount()

      await show()

      expect(toRaster()).toBeInTheDocument()
      expect(last().addVector).toHaveBeenCalledTimes(1)
      expect(last().basemap).toBeNull()
    })

    it('works in a browser that stores nothing', async () => {
      for (const name of ['getItem', 'setItem'] as const) {
        vi.spyOn(Storage.prototype, name).mockImplementation(() => {
          throw new Error('denied')
        })
      }
      const user = userEvent.setup()
      await show()
      await user.click(toVector())
      expect(toRaster()).toBeInTheDocument()
    })

    it('is not there without a vector basemap, also when vector was chosen before', async () => {
      localStorage.setItem('basemap', 'vector')
      fetchMock.mockResolvedValue(Response.json({ ...config, basemap_vector_url: '' }))
      await show()
      expect(screen.queryByRole('button', { name: /raster|vector/ })).not.toBeInTheDocument()
      expect(last().basemap).not.toBeNull()
      expect(last().addVector).not.toHaveBeenCalled()
    })

    it('says when the vector basemap fails, not over the raster one, and tries again', async () => {
      const user = userEvent.setup()
      made.addVector = () => Promise.reject(new Error('no'))
      await show()
      await user.click(toVector())
      expect(screen.getByRole('alert')).toHaveTextContent(basemapText)

      await user.click(toRaster())
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()

      last().addVector.mockResolvedValueOnce([])
      await user.click(toVector())
      expect(last().addVector).toHaveBeenCalledTimes(2)
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    })

    it('says when a tile of the vector basemap fails', async () => {
      const user = userEvent.setup()
      const tiles = new XYZ({ url: 'https://vector.example/{z}/{x}/{y}' })
      made.addVector = () => Promise.resolve([tiles as never])
      await show()
      await user.click(toVector())
      await endTile(tiles, 'error')
      expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    })
  })

  it('stops the request and disposes the map when it is removed', async () => {
    fetchMock.mockReturnValue(new Promise(() => {}))
    const view = await show()
    const signal = fetchMock.mock.calls[0][1]!.signal!
    expect(signal.aborted).toBe(false)
    view.unmount()
    expect(signal.aborted).toBe(true)
    expect(last().dispose).toHaveBeenCalledTimes(1)
    expect(last().imageMap.map.getTargetElement()).toBeFalsy()
  })

  it('keeps one map when React runs the effect twice', async () => {
    made.size = [1000, 500]
    const view = render(
      <StrictMode>
        <MapView layers={one} zoom={toOne} />
      </StrictMode>,
    )
    await act(async () => {})
    expect(maps()).toHaveLength(2)
    expect(maps()[0].dispose).toHaveBeenCalledTimes(1)
    expect(maps()[0].basemap).toBeNull()
    expect(last().basemap).not.toBeNull()
    expect(view.container.querySelectorAll('.ol-viewport')).toHaveLength(1)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(source()).toBeDefined()
    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('abc')
    await endTile(source(), 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
  })

  it('zooms again for a new request, also for the same layer', async () => {
    made.size = [1000, 500]
    const view = await show()
    view.rerender(<MapView layers={one} zoom={toOne} />)
    expect(last().fitLayer).toHaveBeenCalledTimes(1)
    view.rerender(<MapView layers={one} zoom={{ id: 'abc' }} />)
    expect(last().fitLayer).toHaveBeenCalledTimes(2)
    expect(last().fitLayer).toHaveBeenLastCalledWith('abc')
  })

  it('does not move the view when only the layers change', async () => {
    made.size = [1000, 500]
    const view = await show()
    const { imageMap, fitLayer, fitTop } = last()
    act(() => imageMap.map.getView().setCenter([13500000, 1700000]))
    const resolution = imageMap.map.getView().getResolution()

    for (const layers of [[layer('new'), ...one], [layer('abc', false)], []]) {
      view.rerender(<MapView layers={layers} zoom={toOne} />)
    }

    expect(fitLayer).toHaveBeenCalledTimes(1)
    expect(fitTop).not.toHaveBeenCalled()
    expect(imageMap.map.getView().getCenter()).toEqual([13500000, 1700000])
    expect(imageMap.map.getView().getResolution()).toBe(resolution)
  })

  it('zooms to a layer that arrives together with the request', async () => {
    made.size = [1000, 500]
    const view = await show()
    const added = layer('new')
    added.placement.extent = [13480000, 1663470.9, 13485000, 1668511.3]

    view.rerender(<MapView layers={[added, ...one]} zoom={{ id: 'new' }} />)

    expect(last().fitLayer).toHaveBeenLastCalledWith('new')
    const [x] = last().imageMap.map.getView().getCenter()!
    expect(x).toBeCloseTo(13482500, 3)
  })

  it('takes only the latest request when the frame gets its size', async () => {
    const view = await show()
    view.rerender(<MapView layers={[layer('new'), ...one]} zoom={{ id: 'new' }} />)
    expect(last().fitLayer).not.toHaveBeenCalled()
    resize(last().imageMap, 1000, 500)
    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('new')
  })

  it('does not zoom without a request', async () => {
    made.size = [1000, 500]
    await show(one, null)
    expect(last().fitLayer).not.toHaveBeenCalled()
  })

  it('keeps a request until its layer is on the map', async () => {
    made.size = [1000, 500]
    const toNew = { id: 'new' }
    const view = await show(one, toNew)
    expect(last().fitLayer).not.toHaveBeenCalled()

    view.rerender(<MapView layers={[layer('new'), ...one]} zoom={toNew} />)

    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('new')
    view.rerender(<MapView layers={[layer('new', false), ...one]} zoom={toNew} />)
    expect(last().fitLayer).toHaveBeenCalledTimes(1)
  })

  it('drops a waiting request for a newer one', async () => {
    made.size = [1000, 500]
    const view = await show(one, { id: 'new' })

    view.rerender(<MapView layers={one} zoom={toOne} />)
    view.rerender(<MapView layers={[layer('new'), ...one]} zoom={toOne} />)

    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('abc')
  })

  it('ends the request of a removed layer', async () => {
    const view = await show()

    view.rerender(<MapView layers={[]} zoom={toOne} />)
    view.rerender(<MapView layers={one} zoom={toOne} />)
    resize(last().imageMap, 1000, 500)

    expect(last().fitLayer).not.toHaveBeenCalled()
  })

  // Without a view, OpenLayers draws nothing, not even the basemap.
  it('starts with the whole world', async () => {
    made.size = [1000, 500]
    await show([], null)

    const view = last().imageMap.map.getView()
    expect(view.getCenter()).toEqual([0, 0])
    expect(view.getResolution()).toBeCloseTo((2 * 20037508.342789244) / 512, 6)
  })

  it('cannot fit when no layer is visible', async () => {
    const view = await show()
    expect(fitButton()).toBeEnabled()
    view.rerender(<MapView layers={[layer('abc', false)]} zoom={toOne} />)
    expect(fitButton()).toBeDisabled()
    view.rerender(<MapView layers={[]} zoom={toOne} />)
    expect(fitButton()).toBeDisabled()
    view.rerender(<MapView layers={[layer('abc', false), layer('new')]} zoom={toOne} />)
    expect(fitButton()).toBeEnabled()
  })

  it('says it while any visible layer has a failed tile', async () => {
    const two = [layer('abc'), layer('def')]
    const view = await show(two)
    await endTile(source('def'), 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(source('abc'), 'error')
    await endTile(source('def'), 'load')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(source('abc'), 'load')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    // A layer that is added later is heard too.
    view.rerender(<MapView layers={[...two, layer('new')]} zoom={toOne} />)
    await endTile(source('new'), 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
  })

  it('takes the message away when the failed layer is hidden or removed', async () => {
    const view = await show()
    await endTile(source(), 'error')
    view.rerender(<MapView layers={[layer('abc', false)]} zoom={toOne} />)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    // The tile is still failed when the layer is shown again.
    view.rerender(<MapView layers={one} zoom={toOne} />)
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)

    const removed = source()
    view.rerender(<MapView layers={[]} zoom={toOne} />)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    // A late answer of the removed layer, and the same image as a new layer.
    await endTile(removed, 'error')
    view.rerender(<MapView layers={one} zoom={toOne} />)
    expect(source()).not.toBe(removed)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

describe('the parcels of the MapView', () => {
  const parcels: Parcel[] = [
    {
      id: 1,
      outline: [
        [13469000, 1666000],
        [13469100, 1666000],
        [13469100, 1666100],
      ],
    },
  ]
  const drawn: Drawn = { outline: parcels[0].outline, area: 4700 }
  const draws = () =>
    last()
      .imageMap.map.getInteractions()
      .getArray()
      .filter((i) => i instanceof Draw)
  const view = (more: Partial<ComponentProps<typeof MapView>>) => (
    <MapView layers={one} zoom={null} {...more} />
  )
  async function showWith(more: Partial<ComponentProps<typeof MapView>>) {
    const result = render(view(more))
    await act(async () => {})
    return result
  }

  it('are given to the map, also when they change', async () => {
    const result = await showWith({ parcels })
    expect(last().setParcels).toHaveBeenLastCalledWith(parcels)
    result.rerender(view({ parcels: [] }))
    expect(last().setParcels).toHaveBeenLastCalledWith([])
  })

  it('gives the pictures and their opacity to the map, also when they change', async () => {
    const pictures: Picture[] = [
      {
        id: 1,
        url: 'data:image/png;base64,p1',
        pixels: 'p1',
        extent: [13469000, 1666000, 13469100, 1666100],
      },
    ]
    const result = await showWith({ pictures, pictureOpacity: 0.7 })
    expect(last().setPictures).toHaveBeenLastCalledWith(pictures, 0.7)

    result.rerender(view({ pictures, pictureOpacity: 0.2 }))
    expect(last().setPictures).toHaveBeenLastCalledWith(pictures, 0.2)
    result.rerender(view({ pictures: [], pictureOpacity: 0.2 }))
    expect(last().setPictures).toHaveBeenLastCalledWith([], 0.2)
  })

  it('draws while asked to, and gives the drawing to the latest onDrawn', async () => {
    const first = vi.fn()
    const second = vi.fn()
    const result = await showWith({ onDrawn: first })
    expect(draws()).toHaveLength(0)

    result.rerender(view({ drawing: true, onDrawn: first }))
    result.rerender(view({ drawing: true, onDrawn: second }))
    expect(last().startDrawing).toHaveBeenCalledTimes(1)
    act(() => last().startDrawing.mock.calls[0][0](drawn))
    expect(first).not.toHaveBeenCalled()
    expect(second).toHaveBeenCalledExactlyOnceWith(drawn)

    result.rerender(view({ drawing: false }))
    expect(draws()).toHaveLength(0)
  })

  it('ends the drawing early for drawing false, and when it is removed', async () => {
    const result = await showWith({ drawing: true })
    expect(draws()).toHaveLength(1)
    result.rerender(view({ drawing: false }))
    expect(draws()).toHaveLength(0)

    result.rerender(view({ drawing: true }))
    const [draw] = draws()
    const map = last().imageMap.map
    const removed = vi.spyOn(map, 'removeInteraction')
    result.unmount()
    expect(removed).toHaveBeenCalledWith(draw)
  })

  it('zooms to a parcel once for each request, also to a parcel that is new', async () => {
    made.size = [1000, 500]
    const result = await showWith({ parcels: [] })
    const request = { id: 1 }
    result.rerender(view({ parcels, parcelZoom: request }))
    expect(last().fitParcel).toHaveBeenCalledExactlyOnceWith(1)
    const [x] = last().imageMap.map.getView().getCenter()!
    expect(x).toBeCloseTo(13469050, 3)

    result.rerender(view({ parcels: [...parcels], parcelZoom: request }))
    expect(last().fitParcel).toHaveBeenCalledTimes(1)
    result.rerender(view({ parcels, parcelZoom: { id: 1 } }))
    expect(last().fitParcel).toHaveBeenCalledTimes(2)
    result.rerender(view({ parcels, parcelZoom: null }))
    expect(last().fitParcel).toHaveBeenCalledTimes(2)
  })

  it('keeps a zoom to a parcel until the frame has a size', async () => {
    const result = await showWith({ parcels })
    result.rerender(view({ parcels, parcelZoom: { id: 1 } }))
    const { imageMap, fitParcel } = last()
    expect(fitParcel).not.toHaveBeenCalled()

    resize(imageMap, 1000, 500)
    expect(fitParcel).toHaveBeenCalledExactlyOnceWith(1)
    resize(imageMap, 600, 400)
    expect(fitParcel).toHaveBeenCalledTimes(1)
  })

  it('takes only the latest of a zoom to a parcel and one to a layer', async () => {
    const result = await showWith({ parcels })
    const toParcel = { id: 1 }
    result.rerender(view({ parcels, parcelZoom: toParcel }))
    result.rerender(view({ parcels, parcelZoom: toParcel, zoom: { id: 'abc' } }))
    resize(last().imageMap, 1000, 500)

    expect(last().fitLayer).toHaveBeenCalledExactlyOnceWith('abc')
    expect(last().fitParcel).not.toHaveBeenCalled()
  })

  it.each([
    ['', Fragment],
    [' in StrictMode', StrictMode],
  ])('says when the map is there, and when it goes%s', async (_, Mode) => {
    const onReady = vi.fn()
    // A new function for each render, as a parent can give.
    const tree = () => (
      <Mode>
        <MapView layers={one} zoom={null} onReady={(ready) => onReady(ready)} />
      </Mode>
    )
    const result = render(tree())
    await act(async () => {})
    result.rerender(tree())
    expect(onReady.mock.calls).toEqual([[true]])

    result.unmount()
    expect(onReady.mock.calls).toEqual([[true], [false]])
  })

  it('has one drawing in StrictMode, on the map that stays', async () => {
    render(<StrictMode>{view({ drawing: true, parcels })}</StrictMode>)
    await act(async () => {})
    expect(draws()).toHaveLength(1)
    expect(last().setParcels).toHaveBeenLastCalledWith(parcels)
  })

  it('has no drawing, outline or zoom without the props', async () => {
    await show()
    expect(last().startDrawing).not.toHaveBeenCalled()
    expect(last().fitParcel).not.toHaveBeenCalled()
    expect(draws()).toHaveLength(0)
    for (const [list] of last().setParcels.mock.calls) expect(list).toEqual([])
  })
})
