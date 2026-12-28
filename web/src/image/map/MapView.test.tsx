import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type ImageTileSource from 'ol/source/ImageTile.js'
import type XYZ from 'ol/source/XYZ.js'
import { StrictMode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { Placed } from '../../shared/api.ts'
import MapView from './MapView.tsx'
import type { ImageMap } from './mapSetup.ts'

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

const config = {
  basemap_url: 'https://tiles.example/{z}/{x}/{y}.png',
  basemap_attribution: 'Example',
}

// The real maps, so that the tests can reach them and their sources.
interface Made {
  imageMap: ImageMap
  basemap: ImageTileSource | null
  fit: Mock<ImageMap['fit']>
  zoomBy: Mock<ImageMap['zoomBy']>
  dispose: Mock<() => void>
}
const made = vi.hoisted(() => ({
  maps: [] as unknown[],
  // The size of the frame when the map is made. jsdom has none by itself.
  size: null as [number, number] | null,
}))
const maps = () => made.maps as Made[]
const last = () => maps()[maps().length - 1]

vi.mock('./mapSetup.ts', async (importOriginal) => {
  const real = await importOriginal<typeof import('./mapSetup.ts')>()
  return {
    ...real,
    createImageMap(target: HTMLElement, placed: Placed) {
      const imageMap = real.createImageMap(target, placed)
      const item: Made = {
        imageMap,
        basemap: null,
        fit: vi.spyOn(imageMap, 'fit'),
        zoomBy: vi.spyOn(imageMap, 'zoomBy'),
        dispose: vi.spyOn(imageMap.map as unknown as { dispose(): void }, 'dispose'),
      }
      const add = imageMap.addBasemap
      imageMap.addBasemap = (settings) => (item.basemap = add(settings))
      if (made.size) resize(imageMap, ...made.size)
      made.maps.push(item)
      return imageMap
    },
  }
})

// jsdom has no layout. So give the frame a size and let OpenLayers read it.
function resize({ map }: ImageMap, width: number, height: number) {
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
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// Waits until the answer for the settings is used.
async function show() {
  const view = render(<MapView placement={placement} />)
  await act(async () => {})
  return view
}

describe('MapView', () => {
  it('has buttons to zoom and to fit', async () => {
    await show()
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Zoom in' }))
    expect(last().zoomBy).toHaveBeenLastCalledWith(1)
    await user.click(screen.getByRole('button', { name: 'Zoom out' }))
    expect(last().zoomBy).toHaveBeenLastCalledWith(-1)
    expect(last().fit).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Fit' }))
    expect(last().fit).toHaveBeenCalledTimes(1)
  })

  it('fits the image when the frame first has a size, and only then', async () => {
    await show()
    const { imageMap, fit } = last()
    resize(imageMap, 0, 0)
    resize(imageMap, 1000, 0)
    expect(fit).not.toHaveBeenCalled()
    resize(imageMap, 1000, 500)
    expect(fit).toHaveBeenCalledTimes(1)
    resize(imageMap, 600, 400)
    expect(fit).toHaveBeenCalledTimes(1)
  })

  it('fits at once when the frame already has a size', async () => {
    made.size = [1000, 500]
    await show()
    expect(last().fit).toHaveBeenCalledTimes(1)
    resize(last().imageMap, 600, 400)
    expect(last().fit).toHaveBeenCalledTimes(1)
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
    const { basemap, imageMap } = last()
    await endTile(basemap!, 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    await endTile(imageMap.imageSource, 'load')
    expect(screen.getByRole('alert')).toHaveTextContent(basemapText)
    await endTile(basemap!, 'load')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('says when image tiles fail, until a later one loads', async () => {
    await show()
    const { basemap, imageMap } = last()
    await endTile(imageMap.imageSource, 'error')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(basemap!, 'load')
    expect(screen.getByRole('alert')).toHaveTextContent(imageText)
    await endTile(imageMap.imageSource, 'load')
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
    const view = render(
      <StrictMode>
        <MapView placement={placement} />
      </StrictMode>,
    )
    await act(async () => {})
    expect(maps()).toHaveLength(2)
    expect(maps()[0].dispose).toHaveBeenCalledTimes(1)
    expect(maps()[0].basemap).toBeNull()
    expect(last().basemap).not.toBeNull()
    expect(view.container.querySelectorAll('.ol-viewport')).toHaveLength(1)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
