import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen, within, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode, useEffect } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord, NotPlacedReason, Placed, Placement } from '../shared/api.ts'
import type { Images } from '../shared/useImages.ts'
import type { ZoomRequest } from './map/MapView.tsx'
import { recolour } from './map/recolour.ts'
import type { MapLayer, Picture } from './map/mapSetup.ts'

const positionText = 'The map position could not be loaded.'
const mapText = 'The map could not be loaded.'
const controlText = 'Position from control points'
const approximateText = 'Approximate position'
const badges: [NotPlacedReason, string][] = [
  ['no_crs', 'No CRS detected'],
  ['no_position', 'No position in the file'],
  ['local_crs', 'Local coordinate system'],
  ['not_convertible', 'CRS not supported'],
  ['outside_map', 'Outside the map area'],
  ['crosses_180', 'Crosses the 180° line'],
]

function record(id: string, more: Partial<ImageRecord> = {}): ImageRecord {
  return {
    id,
    original_name: `${id}.tif`,
    uploaded_at: '2026-12-25T08:30:15.123456Z',
    file_size: 1000,
    width: 480,
    height: 480,
    band_count: 4,
    band_names: [],
    data_type: 'UInt16',
    nodata: null,
    crs: null,
    pixel_size: null,
    bands_assumed: false,
    ...more,
  }
}

function placed(more: Partial<Placed> = {}): Placed {
  return {
    placed: true,
    crs: 'EPSG:32651',
    source: 'geotransform',
    approximate: false,
    extent: [13467426.9, 1663470.9, 13472436.1, 1668511.3],
    min_zoom: 12,
    max_zoom: 15,
    tiles: '/api/images/abc/tiles/{z}/{x}/{y}?v=1',
    ...more,
  }
}

const notPlaced = (reason: NotPlacedReason): Placement => ({ placed: false, reason })

function deferred() {
  let resolve!: (response: Response) => void
  const promise = new Promise<Response>((r) => (resolve = r))
  return { promise, resolve }
}

// What happened to the module of the map and to its component.
let mapLoads: number
let mapMounts: number
let mapProps: MapProps[]

interface MapProps {
  layers: MapLayer[]
  zoom: ZoomRequest | null
}

function FakeMap(props: MapProps) {
  mapProps.push(props)
  useEffect(() => void mapMounts++, [])
  return <div data-testid="map">{props.layers.map((layer) => layer.placement.tiles)}</div>
}

let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  mapLoads = 0
  mapMounts = 0
  mapProps = []
  // A new ImageView for each test: lazy() keeps the module that it has loaded.
  vi.resetModules()
  vi.doMock('./map/MapView.tsx', () => {
    mapLoads++
    return { default: FakeMap }
  })
  fetchMock = vi.fn<typeof fetch>()
  vi.stubGlobal('fetch', fetchMock)
  // jsdom has no ResizeObserver.
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  )
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// The list of images of a page, with no image and no upload.
function fakeImages(more: Partial<Images> = {}): Images {
  return {
    images: [],
    loaded: true,
    loadFailed: false,
    maxFileBytes: null,
    upload: null,
    uploadMessage: null,
    startUpload: vi.fn(async () => null),
    setUploadMessage: vi.fn(),
    removeFailed: false,
    remove: vi.fn(async () => true),
    downloads: new Map(),
    download: vi.fn(),
    failures: [],
    dismissFailure: vi.fn(),
    ...more,
  }
}

async function loadView() {
  const View = (await import('./ImageView.tsx')).default
  const images = fakeImages()
  return ({ image }: { image: ImageRecord }) => <View image={image} images={images} />
}

async function show(answer: Placement, more: Partial<ImageRecord> = {}) {
  const ImageView = await loadView()
  fetchMock.mockResolvedValueOnce(Response.json(answer))
  return render(<ImageView image={record('abc', more)} />)
}

const requests = () => fetchMock.mock.calls.map(([url]) => url)
// Not the mark "?" of a layer, which is an image too.
const picture = () => screen.queryByRole('img', { name: /\.tif$/ })
// The texts of the header and of the frame. A layer row can say the same.
const note = { selector: '.note' }
const loading = () => screen.queryByText('Loading…', { selector: '.picture p' })
const map = () => screen.queryByTestId('map')
const crs = () => screen.getByText('CRS', { selector: 'dt' }).nextElementSibling
const expectNoBadge = () => {
  for (const [, text] of badges) expect(screen.queryByText(text)).not.toBeInTheDocument()
}

describe('ImageView', () => {
  it('shows the details and "Loading…" before the answer', async () => {
    const ImageView = await loadView()
    fetchMock.mockReturnValue(new Promise(() => {}))
    render(<ImageView image={record('abc', { crs: 'EPSG:4326' })} />)

    expect(loading()).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'abc.tif' })).toBeInTheDocument()
    expect(crs()).toHaveTextContent('EPSG:4326')
    expect(picture()).not.toBeInTheDocument()
    expect(map()).not.toBeInTheDocument()
    expectNoBadge()
    expect(requests()).toEqual(['/api/images/abc/map'])
  })

  it('shows the map of a placed image, with the CRS of the answer', async () => {
    const answer = placed()
    await show(answer, { crs: null })

    expect(await screen.findByTestId('map')).toHaveTextContent(answer.tiles)
    expect(picture()).not.toBeInTheDocument()
    expect(loading()).not.toBeInTheDocument()
    expect(crs()).toHaveTextContent('EPSG:32651')
    expect(screen.queryByText(controlText)).not.toBeInTheDocument()
    expect(screen.queryByText(approximateText)).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expectNoBadge()
    expect(mapLoads).toBe(1)
  })

  it('gives the map one visible layer and the request to zoom to it', async () => {
    const answer = placed()
    await show(answer)
    await screen.findByTestId('map')

    const { layers, zoom } = mapProps.at(-1)!
    expect(layers).toEqual([{ id: 'abc', placement: answer, visible: true, opacity: 1 }])
    expect(layers[0].filter).toBeUndefined()
    expect(zoom).toEqual({ id: 'abc' })
  })

  it('gives the map the address of a display once it is made, and the old one again', async () => {
    const answer = placed()
    await show(answer)
    await screen.findByTestId('map')
    const tiles = '/api/images/abc/tiles/{z}/{x}/{y}?v=1&type=grey'
    const numbers = { min: 1, max: 9, mean: 5, stddev: 2, low: 2, high: 8, codes: null }
    const display = deferred()
    fetchMock.mockResolvedValueOnce(Response.json(numbers)).mockReturnValueOnce(display.promise)

    fireEvent.click(screen.getByRole('button', { name: 'Display of abc.tif' }))
    fireEvent.change(screen.getByRole('combobox', { name: 'Type' }), { target: { value: 'grey' } })
    fireEvent.click(screen.getByRole('button', { name: 'Apply' }))
    await act(async () => {})
    expect(map()).toHaveTextContent(answer.tiles)
    await act(async () => display.resolve(Response.json({ tiles, legend: null })))

    expect(map()).toHaveTextContent(tiles)
    // jsdom's dialog cannot open or close.
    HTMLDialogElement.prototype.showModal = function () {
      this.open = true
    }
    HTMLDialogElement.prototype.close = function () {
      this.open = false
      this.dispatchEvent(new Event('close'))
    }
    fireEvent.click(screen.getByRole('button', { name: 'Reset' }))
    const question = screen.getByRole('dialog', { name: 'Reset the display of this layer?' })
    fireEvent.click(within(question).getByRole('button', { name: 'Reset' }))
    expect(map()).toHaveTextContent(answer.tiles)
  })

  // A new object would change the layers, or zoom again.
  it('gives the map the same layers and request again', async () => {
    const ImageView = await loadView()
    fetchMock.mockResolvedValueOnce(Response.json(placed()))
    const view = render(<ImageView image={record('abc')} />)
    await screen.findByTestId('map')

    view.rerender(<ImageView image={record('abc')} />)

    expect(mapProps.length).toBeGreaterThan(1)
    expect(new Set(mapProps.map((props) => props.layers)).size).toBe(1)
    expect(new Set(mapProps.map((props) => props.zoom)).size).toBe(1)
    expect(new Set(mapProps.map((props) => props.layers[0].placement)).size).toBe(1)
    expect(mapMounts).toBe(1)
    expect(requests()).toHaveLength(1)
  })

  it.each([
    ['control points', { source: 'control_points' as const }, [controlText]],
    ['an approximate place', { approximate: true }, [approximateText]],
    ['both', { source: 'control_points' as const, approximate: true }, [controlText, approximateText]],
  ])('has a note for %s', async (_, more, notes) => {
    await show(placed(more))
    await screen.findByTestId('map')
    for (const note of [controlText, approximateText]) {
      expect(screen.queryAllByText(note)).toHaveLength(notes.includes(note) ? 1 : 0)
    }
  })

  it.each(badges)('shows the plain picture and a badge for %s', async (reason, text) => {
    await show(notPlaced(reason), { crs: 'EPSG:4326' })

    expect(await screen.findByText(text, note)).toHaveClass('note')
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
    expect(map()).not.toBeInTheDocument()
    expect(crs()).toHaveTextContent('EPSG:4326')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(mapLoads).toBe(0)
  })

  it.each(badges.slice(0, 3))(
    'shows the map and a badge for a placed image with %s',
    async (reason, text) => {
      await show(placed({ reason: reason as Placed['reason'], crs: null }))

      expect(await screen.findByTestId('map')).toBeInTheDocument()
      expect(screen.getByText(text, note)).toHaveClass('note')
      expect(picture()).not.toBeInTheDocument()
      expect(crs()).toHaveTextContent('No CRS')
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    },
  )

  it('asks for no map code and no settings for an image that is not placed', async () => {
    await show(notPlaced('no_position'), { bands_assumed: true })

    expect(await screen.findByText('No position in the file', note)).toBeInTheDocument()
    expect(screen.getByText('Band order assumed')).toBeInTheDocument()
    expect(crs()).toHaveTextContent('No CRS')
    await act(async () => {})
    expect(requests()).toEqual(['/api/images/abc/map'])
    expect(mapLoads).toBe(0)
  })

  it.each([
    ['the server answers with an error', () => Promise.resolve(Response.json({}, { status: 500 }))],
    ['there is no connection', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('shows the plain picture and a message when %s', async (_, answer) => {
    const ImageView = await loadView()
    fetchMock.mockImplementationOnce(answer)
    render(<ImageView image={record('abc')} />)

    expect(await screen.findByRole('alert')).toHaveTextContent(positionText)
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
    expect(map()).not.toBeInTheDocument()
    expect(loading()).not.toBeInTheDocument()
    expectNoBadge()
    expect(mapLoads).toBe(0)
  })

  it('says "Image not found" for an image that was removed', async () => {
    const ImageView = await loadView()
    fetchMock.mockResolvedValueOnce(Response.json({ error: 'Image not found.' }, { status: 404 }))
    render(<ImageView image={record('abc')} />)

    expect(await screen.findByRole('alert')).toHaveTextContent('Image not found')
    expect(screen.queryByText(positionText)).not.toBeInTheDocument()
    expect(loading()).not.toBeInTheDocument()
    expect(picture()).not.toBeInTheDocument()
    expect(map()).not.toBeInTheDocument()
    expectNoBadge()
  })

  it('shows the plain picture when the code of the map cannot be loaded', async () => {
    vi.doMock('./map/MapView.tsx', () => {
      throw new TypeError('Failed to fetch dynamically imported module')
    })
    const errors = vi.spyOn(console, 'error').mockImplementation(() => {}) // React logs the error
    HTMLDialogElement.prototype.showModal = function () {
      this.open = true
    }
    const ListPage = (await import('../list/ListPage.tsx')).default
    fetchMock.mockResolvedValueOnce(Response.json([record('abc'), record('def')]))
    fetchMock.mockResolvedValueOnce(Response.json({})) // /api/config
    fetchMock.mockResolvedValueOnce(Response.json(placed()))
    const user = userEvent.setup()
    render(<ListPage />)
    await user.click(await screen.findByRole('link', { name: 'abc.tif' }))

    const dialog = within(await screen.findByRole('dialog'))
    expect(await dialog.findByRole('alert')).toHaveTextContent(mapText)
    expect(dialog.getByRole('img')).toHaveAttribute('src', '/api/images/abc/preview')
    expect(screen.getByRole('link', { name: 'def.tif' })).toBeInTheDocument()
    expect(errors).toHaveBeenCalled()
    expect(errors).toHaveBeenCalledTimes(1) // only the caught error
    expect(errors.mock.calls[0].join(' ')).toContain('LoadBoundary')
  })

  it('removes the map and its notes when the image changes', async () => {
    const ImageView = await loadView()
    fetchMock.mockResolvedValueOnce(
      Response.json(placed({ source: 'control_points', approximate: true })),
    )
    const view = render(<ImageView image={record('abc')} />)
    await screen.findByTestId('map')
    const second = deferred()
    fetchMock.mockReturnValueOnce(second.promise)

    view.rerender(<ImageView image={record('def')} />)

    expect(map()).not.toBeInTheDocument()
    expect(screen.queryByText(controlText)).not.toBeInTheDocument()
    expect(screen.queryByText(approximateText)).not.toBeInTheDocument()
    expect(loading()).toBeInTheDocument()
    expect(crs()).toHaveTextContent('No CRS')
    await act(async () => second.resolve(Response.json(notPlaced('no_crs'))))
    expect(await screen.findByText('No CRS detected', note)).toBeInTheDocument()
    expect(map()).not.toBeInTheDocument()
    expect(picture()).toHaveAttribute('src', '/api/images/def/preview')
  })

  it('makes a new map for another placed image', async () => {
    const ImageView = await loadView()
    fetchMock.mockResolvedValueOnce(Response.json(placed({ tiles: '/a' })))
    const view = render(<ImageView image={record('abc')} />)
    await screen.findByText('/a')

    fetchMock.mockResolvedValueOnce(Response.json(placed({ tiles: '/b' })))
    view.rerender(<ImageView image={record('def')} />)

    await screen.findByText('/b')
    expect(mapMounts).toBe(2)
  })

  it('ignores a late answer for the image before', async () => {
    const ImageView = await loadView()
    const first = deferred()
    fetchMock.mockReturnValueOnce(first.promise)
    const view = render(<ImageView image={record('abc')} />)
    fetchMock.mockResolvedValueOnce(Response.json(notPlaced('no_crs')))
    view.rerender(<ImageView image={record('def')} />)
    await screen.findByText('No CRS detected', note)

    await act(async () => first.resolve(Response.json(placed())))

    expect(screen.getByText('No CRS detected', note)).toBeInTheDocument()
    expect(map()).not.toBeInTheDocument()
    expect(crs()).toHaveTextContent('No CRS')
    expect(mapLoads).toBe(0)
  })

  it('stops the request when it is removed, without a word on the console', async () => {
    const error = vi.spyOn(console, 'error')
    const warn = vi.spyOn(console, 'warn')
    const ImageView = await loadView()
    // Like fetch: the request fails when it is aborted.
    fetchMock.mockImplementationOnce(
      (_, init) =>
        new Promise((_, reject) =>
          init!.signal!.addEventListener('abort', () => reject(init!.signal!.reason)),
        ),
    )
    const view = render(<ImageView image={record('abc')} />)
    const signal = fetchMock.mock.calls[0][1]!.signal!
    expect(signal.aborted).toBe(false)

    view.unmount()
    await act(async () => {})

    expect(signal.aborted).toBe(true)
    expect(requests()).toEqual(['/api/images/abc/map'])
    expect(error).not.toHaveBeenCalled()
    expect(warn).not.toHaveBeenCalled()
  })
})

describe('the viewer with layers', () => {
  // The answers for the map position, by the id of the image.
  let positions: Record<string, Placement | Promise<Response>>
  const at = (id: string) => placed({ tiles: `/${id}` })

  beforeEach(() => {
    positions = { abc: at('abc'), def: at('def'), ghi: at('ghi') }
    fetchMock.mockImplementation(async (url) => {
      const answer = positions[String(url).split('/')[3]]
      return answer instanceof Promise ? answer : Response.json(answer)
    })
    // jsdom's dialog cannot open or close.
    HTMLDialogElement.prototype.showModal = function () {
      this.open = true
    }
  })

  const others = [record('def'), record('ghi')]

  async function view(more: Partial<Images> = {}, strict = false) {
    const ImageView = (await import('./ImageView.tsx')).default
    const images = fakeImages({ images: [record('abc'), ...others], ...more })
    const user = userEvent.setup({ applyAccept: false })
    const element = <ImageView image={record('abc')} images={images} />
    const shown = render(strict ? <StrictMode>{element}</StrictMode> : element)
    await act(async () => {})
    return { user, images, ...shown }
  }

  type User = Awaited<ReturnType<typeof view>>['user']

  // A click on the image in the tab Images.
  async function add(user: User, id: string) {
    await user.click(screen.getByRole('tab', { name: 'Images' }))
    await user.click(screen.getByRole('button', { name: `Add ${id}.tif to the layers` }))
    await act(async () => {})
  }

  async function remove(user: User, id: string) {
    await user.click(screen.getByRole('tab', { name: 'Layers' }))
    await user.click(screen.getByRole('button', { name: `Remove ${id}.tif from the layers` }))
  }

  const given = () => mapProps.at(-1)!
  const ids = () => given().layers.map((layer) => layer.id)
  const heading = () => screen.getByRole('heading', { level: 1 })
  const tab = (name: string) => screen.getByRole('tab', { name })
  const viewer = () => heading().closest('header')!.parentElement!
  const tiff = (name = 'new.tif') => new File(['data'], name)
  const dragged = (files: File[], types = ['Files']) => ({ dataTransfer: { types, files } })
  const drop = (...files: File[]) => act(async () => void fireEvent.drop(viewer(), dragged(files)))

  it('opens on the tab Layers, with the clicked image as the only layer', async () => {
    await view()

    expect(tab('Layers')).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('checkbox', { name: 'Show abc.tif' })).toBeChecked()
    expect(screen.getAllByRole('checkbox')).toHaveLength(1)
  })

  // Opens the panel of a layer, moves two sliders, applies, and goes back.
  async function fade(user: User, id: string) {
    await user.click(screen.getByRole('tab', { name: 'Layers' }))
    await user.click(screen.getByRole('button', { name: `Display of ${id}.tif` }))
    const slide = (name: string, value: string) =>
      fireEvent.input(screen.getByRole('slider', { name }), { target: { value } })
    slide('Opacity', '40')
    slide('Contrast', '20')
    await user.click(screen.getByRole('button', { name: 'Apply' }))
    await user.click(screen.getByRole('button', { name: 'Back to the layers' }))
  }

  const faded = 'rendering-b0-c20-g1-s0'
  const filter = () => document.getElementById(faded)

  it('gives the map the opacity and the filter of a layer, and has the filter', async () => {
    const { user } = await view()
    expect(filter()).not.toBeInTheDocument()

    await fade(user, 'abc')

    expect(given().layers[0]).toMatchObject({ opacity: 0.4, filter: `url("#${faded}")` })
    expect(filter()!.tagName).toBe('filter')
  })

  it('keeps the filter of a layer when another one with the same values is removed', async () => {
    const { user } = await view()
    await add(user, 'def')
    await fade(user, 'abc')
    await fade(user, 'def')

    await remove(user, 'def')

    expect(given().layers).toEqual([expect.objectContaining({ id: 'abc', opacity: 0.4 })])
    expect(filter()).toBeInTheDocument()
  })

  it('adds an opened image on top and zooms to it, and keeps the header', async () => {
    positions.def = placed({ tiles: '/def', reason: 'no_crs', crs: null })
    const { user } = await view()

    await add(user, 'def')

    expect(ids()).toEqual(['def', 'abc'])
    expect(given().zoom).toEqual({ id: 'def' })
    expect(heading()).toHaveTextContent('abc.tif')
    expect(crs()).toHaveTextContent('EPSG:32651')
    expect(screen.queryByText('No CRS detected', note)).not.toBeInTheDocument()
    expect(mapMounts).toBe(1)
  })

  it('only zooms to an image that is a layer already', async () => {
    const { user } = await view()
    await add(user, 'def')
    const { layers, zoom } = given()

    await user.click(screen.getByRole('button', { name: 'Add abc.tif to the layers' }))

    expect(given().zoom).toEqual({ id: 'abc' })
    expect(given().layers).toBe(layers)
    await user.click(screen.getByRole('button', { name: 'Add def.tif to the layers' }))
    expect(given().zoom).not.toBe(zoom)
    expect(requests()).toEqual(['/api/images/abc/map', '/api/images/def/map'])
  })

  it('zooms with "Zoom to layer"', async () => {
    await view()
    const { zoom } = given()

    fireEvent.contextMenu(screen.getByRole('listitem'))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Zoom to layer' }))

    expect(given().zoom).toEqual({ id: 'abc' })
    expect(given().zoom).not.toBe(zoom)
  })

  it('shows the map for a second image that is placed, and zooms to it', async () => {
    positions.abc = notPlaced('outside_map')
    const second = deferred()
    positions.def = second.promise
    const { user } = await view()

    await add(user, 'def')
    // The plain picture stays while the position of the other one loads.
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
    expect(map()).not.toBeInTheDocument()
    await act(async () => second.resolve(Response.json(at('def'))))

    expect(await screen.findByTestId('map')).toBeInTheDocument()
    expect(ids()).toEqual(['def'])
    expect(given().zoom).toEqual({ id: 'def' })
    expect(picture()).not.toBeInTheDocument()
    expect(screen.getByText('Outside the map area', note)).toBeInTheDocument()
  })

  it('goes back to the plain picture without a placed layer', async () => {
    positions.abc = notPlaced('outside_map')
    const { user } = await view()
    await add(user, 'def')

    await remove(user, 'def')

    expect(map()).not.toBeInTheDocument()
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
  })

  it('keeps the map and the header after the clicked image is removed', async () => {
    positions.abc = placed({ tiles: '/abc', source: 'control_points', approximate: true })
    const { user } = await view()

    await remove(user, 'abc')

    expect(ids()).toEqual([])
    expect(mapMounts).toBe(1)
    expect(map()).toBeInTheDocument()
    expect(heading()).toHaveTextContent('abc.tif')
    expect(crs()).toHaveTextContent('EPSG:32651')
    expect(screen.getByText(controlText)).toBeInTheDocument()
    expect(screen.getByText(approximateText)).toBeInTheDocument()
  })

  it('shows the map without layers when an image that is not placed is removed', async () => {
    positions.abc = notPlaced('crosses_180')
    const { user } = await view()

    await remove(user, 'abc')

    expect(await screen.findByTestId('map')).toBeInTheDocument()
    expect(ids()).toEqual([])
    expect(picture()).not.toBeInTheDocument()
    expect(screen.getByText('Crosses the 180° line', note)).toBeInTheDocument()
  })

  // The same map: another one would load all again and lose the view.
  it('keeps the map while the only layer is added again', async () => {
    const { user } = await view()
    await remove(user, 'abc')
    const again = deferred()
    positions.abc = again.promise

    await add(user, 'abc')
    expect(map()).toBeInTheDocument()
    expect(crs()).toHaveTextContent('EPSG:32651')
    await act(async () => again.resolve(Response.json(at('abc'))))

    expect(ids()).toEqual(['abc'])
    expect(mapMounts).toBe(1)
  })

  it('says "Loading…" while the clicked image waits for its first answer', async () => {
    positions.abc = deferred().promise
    const { user } = await view()
    await add(user, 'def')
    expect(await screen.findByTestId('map')).toBeInTheDocument()

    await remove(user, 'def')

    expect(loading()).toBeInTheDocument()
    expect(map()).not.toBeInTheDocument()
  })

  it('keeps the badge and notes when a later request for the clicked image fails', async () => {
    positions.abc = placed({ reason: 'no_crs', crs: null, approximate: true })
    const { user } = await view()
    await remove(user, 'abc')
    positions.abc = Promise.resolve(Response.json({}, { status: 500 }))

    await add(user, 'abc')

    expect(screen.getByText('No CRS detected', note)).toBeInTheDocument()
    expect(screen.getByText(approximateText)).toBeInTheDocument()
  })

  it('has the badge of a clicked image that is removed before the answer', async () => {
    const first = deferred()
    positions.abc = first.promise
    const { user } = await view()
    await remove(user, 'abc')

    await act(async () =>
      first.resolve(Response.json(placed({ reason: 'no_crs', crs: null }))),
    )

    expect(screen.getByText('No CRS detected', note)).toBeInTheDocument()
    expect(screen.queryByRole('checkbox', { hidden: true })).not.toBeInTheDocument()
    expect(ids()).toEqual([])
  })

  it('adds no layer for an upload that ends after the viewer is closed', async () => {
    const add = vi.fn()
    vi.doMock('./sidebar/layers.ts', async (importOriginal) => {
      const real = await importOriginal<typeof import('./sidebar/layers.ts')>()
      return { ...real, useLayers: (first: ImageRecord) => ({ ...real.useLayers(first), add }) }
    })
    try {
      let end!: (image: ImageRecord) => void
      const startUpload = () => new Promise<ImageRecord>((resolve) => (end = resolve))
      const { unmount } = await view({ startUpload })
      await drop(tiff())

      unmount()
      await act(async () => end(record('def')))

      expect(add).not.toHaveBeenCalled()
    } finally {
      vi.doUnmock('./sidebar/layers.ts')
    }
  })

  const failing = () => Promise.resolve(Response.json({}, { status: 500 }))

  it('zooms to a failed layer when its position arrives after a second click', async () => {
    positions.def = failing()
    const { user } = await view()
    await add(user, 'def')
    const again = deferred()
    positions.def = again.promise

    await add(user, 'def')
    const { zoom } = given()
    expect(zoom).toEqual({ id: 'def' })
    expect(ids()).toEqual(['abc'])
    await act(async () => again.resolve(Response.json(at('def'))))

    expect(ids()).toEqual(['def', 'abc'])
    expect(given().zoom).toBe(zoom)
  })

  it('asks again for the clicked image after a failure, and shows its map', async () => {
    positions.abc = failing()
    const { user } = await view()
    expect(screen.getByRole('alert')).toHaveTextContent(positionText)
    const again = deferred()
    positions.abc = again.promise

    await add(user, 'abc')
    expect(loading()).toBeInTheDocument()
    await act(async () => again.resolve(Response.json(at('abc'))))

    expect(await screen.findByTestId('map')).toBeInTheDocument()
    expect(ids()).toEqual(['abc'])
    expect(given().zoom).toEqual({ id: 'abc' })
  })

  it('has the badge, the band note and the position notes in this order', async () => {
    positions.abc = placed({ reason: 'no_crs', source: 'control_points', approximate: true })
    const ImageView = (await import('./ImageView.tsx')).default
    render(<ImageView image={record('abc', { bands_assumed: true })} images={fakeImages()} />)
    await screen.findByTestId('map')

    const notes = [...document.querySelectorAll('header .note')].map((item) => item.textContent)
    expect(notes).toEqual(['No CRS detected', 'Band order assumed', controlText, approximateText])
  })

  it('keeps the map when layers are hidden and removed', async () => {
    const { user } = await view()
    await add(user, 'def')

    await user.click(tab('Layers'))
    await user.click(screen.getByRole('checkbox', { name: 'Show def.tif' }))
    expect(given().layers[0].visible).toBe(false)
    await remove(user, 'def')

    expect(ids()).toEqual(['abc'])
    expect(mapMounts).toBe(1)
  })

  it('removes the layer of a deleted image, also of the clicked one', async () => {
    const { user, images } = await view()

    await user.click(tab('Images'))
    await user.click(screen.getByRole('button', { name: 'Delete abc.tif' }))

    expect(images.remove).toHaveBeenCalledExactlyOnceWith(record('abc'))
    expect(ids()).toEqual([])
    expect(heading()).toHaveTextContent('abc.tif')
  })

  it.each([
    ['dropped', (file: File) => drop(file)],
    [
      'chosen',
      async (file: File, user: User) => {
        await user.click(tab('Images'))
        await user.upload(document.querySelector<HTMLInputElement>('input[type="file"]')!, file)
        await act(async () => {})
      },
    ],
  ])('makes a %s file the top layer and zooms to it', async (_, give) => {
    const startUpload = vi.fn(async () => record('def'))
    const { user } = await view({ startUpload })
    const file = tiff()

    await give(file, user)

    expect(startUpload).toHaveBeenCalledExactlyOnceWith(file)
    expect(tab('Images')).toHaveAttribute('aria-selected', 'true')
    expect(ids()).toEqual(['def', 'abc'])
    expect(given().zoom).toEqual({ id: 'def' })
  })

  it('adds the uploaded image in StrictMode too', async () => {
    await view({ startUpload: async () => record('def') }, true)

    await drop(tiff())

    expect(ids()).toEqual(['def', 'abc'])
  })

  it('adds nothing when the upload fails or is refused', async () => {
    await view()

    await drop(tiff())

    expect(tab('Images')).toHaveAttribute('aria-selected', 'true')
    expect(ids()).toEqual(['abc'])
  })

  it('refuses two files at once', async () => {
    const { images } = await view()

    await drop(tiff('a.tif'), tiff('b.tif'))

    expect(images.startUpload).not.toHaveBeenCalled()
    expect(images.setUploadMessage).toHaveBeenCalledExactlyOnceWith('Drop one file at a time.')
    expect(tab('Images')).toHaveAttribute('aria-selected', 'true')
  })

  it('opens a collapsed sidebar for a dropped file', async () => {
    const { user } = await view()
    await user.click(screen.getByRole('button', { name: 'Hide the sidebar' }))

    await drop(tiff())

    expect(tab('Images')).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('button', { name: 'Upload a GeoTIFF' })).toBeVisible()
  })

  it('says where to drop while a file is over the viewer, not for text', async () => {
    await view()
    const hint = () => screen.queryByText('Drop the file to upload it')

    fireEvent.dragEnter(viewer(), dragged([], ['text/plain']))
    expect(hint()).not.toBeInTheDocument()
    fireEvent.dragEnter(screen.getByRole('tablist'), dragged([]))
    expect(hint()).toBeInTheDocument()
    fireEvent.dragLeave(viewer(), { relatedTarget: null })
    expect(hint()).not.toBeInTheDocument()
  })

  const text = 'new.tif could not be uploaded. Bad file.'
  const failure = { kind: 'upload' as const, id: '', name: 'new.tif', text }
  // The tab Images has other alerts, so the notice is found by its text.
  const notice = (message = text) => screen.queryByText(message, { selector: '[role="alert"]' })
  const downloadText = 'def.tif could not be downloaded. Please try again.'
  const download = { kind: 'download' as const, id: 'def', name: 'def.tif', text: downloadText }
  const hide = () => screen.getByRole('button', { name: 'Hide the sidebar' })

  it.each(['Layers', 'Images'])('shows a failure over the tab %s', async (name) => {
    const { user } = await view({ failures: [failure, download] })

    await user.click(tab(name))

    for (const message of [text, downloadText]) {
      expect(notice(message)).toBeVisible()
      expect(viewer()).toContainElement(notice(message))
    }
    expect(tab(name)).toHaveAttribute('aria-selected', 'true')
    expect(mapMounts).toBe(1)
  })

  it.each(['Layers', 'Images'])(
    'shows a failure with a collapsed sidebar, on the tab %s',
    async (name) => {
      const { user } = await view({ failures: [failure] })
      await user.click(tab(name))

      await user.click(hide())

      expect(notice()).toBeVisible()
    },
  )

  it('keeps the failure when the user changes the tab', async () => {
    const { user, images } = await view({ failures: [failure] })

    for (const name of ['Images', 'Layers']) {
      await user.click(tab(name))
      expect(notice()).toBeVisible()
    }
    expect(images.dismissFailure).not.toHaveBeenCalled()
  })

  // The failure arrives while the viewer is open.
  async function openThenFail(name: string) {
    const shown = await view()
    await shown.user.click(tab(name))
    const focused = document.activeElement
    const fail = async () => {
      const ImageView = (await import('./ImageView.tsx')).default
      const images = { ...shown.images, failures: [failure] }
      shown.rerender(<ImageView image={record('abc')} images={images} />)
      await act(async () => {})
    }
    return { ...shown, focused, fail }
  }

  it.each(['Layers', 'Images'])(
    'shows a failure that arrives on the tab %s, and changes nothing else',
    async (name) => {
      const { focused, fail } = await openThenFail(name)
      expect(focused).toBe(tab(name))
      expect(notice()).not.toBeInTheDocument()
      const { zoom } = given()
      const renders = mapProps.length

      await fail()

      expect(notice()).toBeVisible()
      expect(focused).toHaveFocus()
      expect(tab(name)).toHaveAttribute('aria-selected', 'true')
      expect(mapMounts).toBe(1)
      // A new object would move the map.
      expect(mapProps.length).toBeGreaterThan(renders)
      expect(given().zoom).toBe(zoom)
    },
  )

  it('closes one failure', async () => {
    const { user, images } = await view({ failures: [failure] })

    await user.click(screen.getByRole('button', { name: 'Close the message for new.tif' }))

    expect(images.dismissFailure).toHaveBeenCalledExactlyOnceWith(failure)
  })

  describe('the NDVI tab', () => {
    const choice = {
      available: true,
      reason: null,
      bands: [1, 2, 3, 4],
      red: 3,
      nir: 4,
      confirm: false,
    }
    const outline: [number, number][] = [
      [13468000, 1665000],
      [13468100, 1665000],
      [13468100, 1665100],
    ]
    let narrow: boolean
    let posts: unknown[]
    let replies: Response[] // to the requests for NDVI, in order; else no answer

    beforeEach(() => {
      narrow = false
      posts = []
      replies = []
      vi.stubGlobal('matchMedia', (query: string) => ({
        matches: query === '(width < 40rem)' && narrow,
      }))
      fetchMock.mockImplementation(async (url, init) => {
        const [, , , id, part] = String(url).split('/')
        if (part === 'map') return Response.json(positions[id])
        if (init?.method !== 'POST') return Response.json(choice)
        posts.push(JSON.parse(String(init.body)))
        return replies.shift() ?? new Promise<Response>(() => {})
      })
    })

    type Props = MapProps & {
      parcels: { id: number; outline: [number, number][] }[]
      drawing: boolean
      parcelZoom: { id: number } | null
      onDrawn(drawn: { outline: [number, number][]; area: number }): void
      onReady(ready: boolean): void
    }
    const map = () => given() as Props
    const ready = (is = true) => act(async () => map().onReady(is))
    const button = (name: string) => screen.getByRole('button', { name })
    const sidebarShown = () => screen.queryByRole('tablist') !== null
    const escape = () => fireEvent.keyDown(document.body, { key: 'Escape' })

    async function openTab(isReady = true) {
      const shown = await view()
      await screen.findByTestId('map')
      if (isReady) await ready()
      await shown.user.click(tab('NDVI'))
      await act(async () => {})
      return shown
    }

    async function startDrawing() {
      const shown = await openTab()
      await shown.user.click(button('Draw a parcel'))
      expect(map().drawing).toBe(true)
      return shown
    }

    describe('the colours of the parcels', () => {
      const answer = (png: string | null, valid = 10) =>
        Response.json({
          mean: valid ? 0.5 : null,
          min: valid ? 0.1 : null,
          max: valid ? 0.9 : null,
          stddev: valid ? 0.1 : null,
          pixels: 10,
          valid,
          classes: [0, 0, 0, valid],
          picture: png && {
            png,
            extent: [13468000, 1665000, 13468100, 1665100],
            colors: ['#2563eb', '#d6a15c', '#c7e34b', '#15803d'],
          },
        })
      const picture = (id: number, png: string): Picture => ({
        id,
        url: `data:image/png;base64,${png}`,
        pixels: png,
        extent: [13468000, 1665000, 13468100, 1665100],
      })
      const colored = () => map() as Props & { pictures: Picture[]; pictureOpacity: number }
      const draw = () => act(async () => map().onDrawn({ outline, area: 5000 }))
      const colourSwitch = () => screen.getByRole('checkbox', { name: 'Colour the parcels' })

      async function withParcel(reply: Response) {
        const shown = await startDrawing()
        replies.push(reply)
        await draw()
        return shown
      }

      it('gives the map the picture of each parcel, at 70%', async () => {
        const { user } = await withParcel(answer('p1'))
        expect(colored().pictures).toEqual([picture(1, 'p1')])
        expect(colored().pictureOpacity).toBe(0.7)

        replies.push(answer('p2'))
        await user.click(button('Draw a parcel'))
        await draw()
        expect(colored().pictures).toEqual([picture(1, 'p1'), picture(2, 'p2')])
      })

      it('changes the opacity without a request and without new pictures', async () => {
        const { user } = await withParcel(answer('p1'))
        const { pictures } = colored()
        const before = requests().length

        fireEvent.change(screen.getByRole('slider', { name: 'Opacity' }), {
          target: { value: '25' },
        })

        expect(colored().pictureOpacity).toBe(0.25)
        expect(colored().pictures).toBe(pictures)
        expect(requests()).toHaveLength(before)
        // Another tab keeps the state.
        await user.click(tab('Layers'))
        expect(colored().pictureOpacity).toBe(0.25)
        expect(colored().pictures).toBe(pictures)
        await user.click(tab('NDVI'))
        expect(screen.getByRole('slider', { name: 'Opacity' })).toHaveValue('25')
      })

      it('takes the pictures away and back with the switch', async () => {
        const { user } = await withParcel(answer('p1'))
        const before = requests().length

        await user.click(colourSwitch())
        expect(colored().pictures).toEqual([])
        await user.click(tab('Layers'))
        await user.click(tab('NDVI'))
        expect(colourSwitch()).not.toBeChecked()

        await user.click(colourSwitch())
        expect(colored().pictures).toEqual([picture(1, 'p1')])
        expect(requests()).toHaveLength(before)
      })

      it('takes the picture of a removed parcel away', async () => {
        const { user } = await withParcel(answer('p1'))

        await user.click(button('Remove parcel 1'))

        expect(colored().pictures).toEqual([])
      })

      it('has the pictures of the chosen image', async () => {
        const { user } = await view()
        await add(user, 'def')
        await ready()
        await user.click(tab('NDVI'))
        await act(async () => {})
        const images = screen.getByRole('combobox', { name: 'Image' })
        await user.selectOptions(images, 'abc')
        replies.push(answer('abc1'))
        await user.click(button('Draw a parcel'))
        await draw()
        expect(colored().pictures).toEqual([picture(1, 'abc1')])

        // While the other one is loading, there are no colours.
        let arrive!: (response: Response) => void
        const later = new Promise<Response>((resolve) => (arrive = resolve))
        replies.push(later as unknown as Response)
        await user.selectOptions(images, 'def')
        expect(colored().pictures).toEqual([])
        await act(async () => arrive(answer('def1')))
        expect(colored().pictures).toEqual([picture(1, 'def1')])

        await user.selectOptions(images, 'abc')
        expect(colored().pictures).toEqual([picture(1, 'abc1')])
      })

      it('has no colours after "Use these bands" until the new result is there', async () => {
        const { user } = await withParcel(answer('p1'))
        let arrive!: (response: Response) => void
        replies.push(new Promise<Response>((r) => (arrive = r)) as unknown as Response)

        await user.selectOptions(screen.getByRole('combobox', { name: 'Red' }), '1')
        // Not used yet: the result and its colours are still those of the old bands.
        expect(colored().pictures).toEqual([picture(1, 'p1')])
        await user.click(button('Use these bands'))

        expect(posts.at(-1)).toMatchObject({ red: 1, nir: 4 })
        expect(colored().pictures).toEqual([])
        await act(async () => arrive(answer('new')))
        expect(colored().pictures).toEqual([picture(1, 'new')])
      })

      it('has the colours of the next image when the layer of the chosen one is removed', async () => {
        const { user } = await view()
        await add(user, 'def')
        await ready()
        await user.click(tab('NDVI'))
        await act(async () => {})
        const images = screen.getByRole('combobox', { name: 'Image' })
        await user.selectOptions(images, 'abc')
        replies.push(answer('abc1'))
        await user.click(button('Draw a parcel'))
        await draw()
        expect(colored().pictures).toEqual([picture(1, 'abc1')])
        let arrive!: (response: Response) => void
        replies.push(new Promise<Response>((r) => (arrive = r)) as unknown as Response)

        await remove(user, 'abc')
        await user.click(tab('NDVI'))

        expect(images).toHaveValue('def')
        expect(colored().pictures).toEqual([])
        await act(async () => arrive(answer('def1')))
        expect(colored().pictures).toEqual([picture(1, 'def1')])

        // Without a layer that can be measured, there are no colours.
        await remove(user, 'def')
        expect(colored().pictures).toEqual([])
      })

      it.each([
        ['is loading', () => new Promise<Response>(() => {}) as unknown as Response],
        ['failed', () => Response.json({}, { status: 500 })],
        ['has no data', () => answer(null, 0)],
        ['cannot be coloured', () => answer(null)],
      ])('has no picture for a result that %s', async (_, reply) => {
        await withParcel(reply())
        expect(colored().pictures).toEqual([])
      })

      it('has no picture for a parcel outside the image', async () => {
        await startDrawing()
        const far = outline.map(([x, y]) => [x + 1e6, y] as [number, number])

        await act(async () => map().onDrawn({ outline: far, area: 5000 }))

        expect(screen.getByText('Outside this image')).toBeInTheDocument()
        expect(colored().pictures).toEqual([])
      })
    })

    describe('the colours of the classes', () => {
      // A real palette PNG of 5 x 1 pixels, and the same with red water.
      const png =
        'iVBORw0KGgoAAAANSUhEUgAAAAUAAAABCAMAAAAhIJTBAAAAD1BMVEUAAAAlY+vWoVzH40sVgD16rehGAAAAAXRSTlMAQObYZgAAAA5JREFUeJxjYGBkYmYBAAAaAAswLpoOAAAAAElFTkSuQmCC'
      const red = recolour(png, ['#ff0000', '#d6a15c', '#c7e34b', '#15803d'])
      const reply = () =>
        Response.json({
          mean: 0.5,
          min: 0.1,
          max: 0.9,
          stddev: 0.1,
          pixels: 10,
          valid: 10,
          classes: [10, 0, 0, 0],
          picture: {
            png,
            extent: [13468000, 1665000, 13468100, 1665100],
            colors: ['#2563eb', '#d6a15c', '#c7e34b', '#15803d'],
          },
        })
      const shownPictures = () => (map() as Props & { pictures: Picture[] }).pictures
      const addresses = () => shownPictures().map((picture) => picture.url)
      const address = (data: string) => `data:image/png;base64,${data}`
      const water = () => screen.getAllByRole('button', { name: 'Change the colour of Water' })
      const popup = () => screen.queryByRole('dialog')

      beforeEach(() => {
        // jsdom hides a popover, and cannot show one.
        HTMLElement.prototype.showPopover = function (this: HTMLElement) {
          this.style.display = 'block'
        }
      })
      afterEach(() => {
        delete (HTMLElement.prototype as Partial<HTMLElement>).showPopover
        // First: the viewer saves what is not saved yet when it closes.
        cleanup()
        localStorage.clear()
      })
      const stored = () => localStorage.getItem('classColours')
      const RED = '{"0":"#ff0000"}'

      async function withParcel() {
        const shown = await startDrawing()
        replies.push(reply())
        await act(async () => map().onDrawn({ outline, area: 5000 }))
        return shown
      }

      async function makeWaterRed(user: User) {
        await user.click(water()[0])
        fireEvent.change(screen.getByRole('textbox', { name: 'Code' }), {
          target: { value: '#ff0000' },
        })
      }

      it('gives the map the new colour, also for a new parcel, without a request', async () => {
        const { user } = await withParcel()
        expect(red).not.toBe(png)
        expect(addresses()).toEqual([address(png)])
        const before = requests().length

        await makeWaterRed(user)

        expect(addresses()).toEqual([address(red)])
        // The same pixels: the map keeps the old picture until the new one is there.
        expect(shownPictures()[0].pixels).toBe(png)
        expect(requests()).toHaveLength(before)

        replies.push(reply())
        await user.click(button('Draw a parcel'))
        await act(async () => map().onDrawn({ outline, area: 5000 }))
        expect(addresses()).toEqual([address(red), address(red)])

        await user.click(button('Reset colours'))
        expect(addresses()).toEqual([address(png), address(png)])
      })

      it('keeps the colour for the next visit', async () => {
        const first = await withParcel()
        await makeWaterRed(first.user)
        cleanup()

        await withParcel()

        expect(addresses()).toEqual([address(red)])
        expect(button('Reset colours')).toBeInTheDocument()
      })

      it('stores the colour when the changes stop, not with each one', async () => {
        const { user } = await withParcel()
        await user.click(water()[0])
        const write = vi.spyOn(Storage.prototype, 'setItem')

        for (const value of ['#00ff00', '#0000ff', '#ff0000']) {
          fireEvent.change(screen.getByRole('textbox', { name: 'Code' }), { target: { value } })
        }
        expect(write).not.toHaveBeenCalled()
        // The popup closes: the last colour is stored all the same.
        escape()

        await waitFor(() => expect(stored()).toBe(RED))
        expect(write).toHaveBeenCalledOnce()
      })

      it('stores the colour at once when the page is left', async () => {
        const { user } = await withParcel()
        await makeWaterRed(user)
        expect(stored()).toBeNull()

        fireEvent(window, new Event('pagehide'))

        expect(stored()).toBe(RED)
      })

      it('stores the colour at once when the viewer closes', async () => {
        const { user } = await withParcel()
        await makeWaterRed(user)
        expect(stored()).toBeNull()

        cleanup()

        expect(stored()).toBe(RED)
      })

      it('keeps the colour for another image', async () => {
        const { user } = await withParcel()
        await makeWaterRed(user)
        await user.click(screen.getByRole('tab', { name: 'Images' }))
        await user.click(screen.getByRole('button', { name: 'Add def.tif to the layers' }))
        await act(async () => {})
        await user.click(tab('NDVI'))

        replies.push(reply())
        await user.selectOptions(screen.getByRole('combobox', { name: 'Image' }), 'def')
        await act(async () => {})

        expect(posts).toHaveLength(2)
        expect(addresses()).toEqual([address(red)])
        const squares = water().map(
          (button) =>
            button.closest('li')!.querySelector<HTMLElement>('[aria-hidden] > span')!.style
              .backgroundColor,
        )
        expect(squares).toEqual(['rgb(255, 0, 0)'])
      })

      it('ignores stored colours that are not valid', async () => {
        localStorage.setItem('classColours', '{"0":"red","1":7}')

        await withParcel()

        expect(addresses()).toEqual([address(png)])
        expect(screen.queryByRole('button', { name: 'Reset colours' })).not.toBeInTheDocument()
      })

      it('closes with Escape before the drawing ends', async () => {
        const { user } = await withParcel()
        await user.click(button('Draw a parcel'))
        await user.click(water()[0])

        escape()
        expect(popup()).not.toBeInTheDocument()
        expect(map().drawing).toBe(true)

        escape()
        expect(map().drawing).toBe(false)
      })
    })

    it('asks for the bands only when the tab is opened', async () => {
      const { user } = await view()
      await user.click(tab('Images'))
      expect(requests()).toEqual(['/api/images/abc/map'])

      await user.click(tab('NDVI'))
      expect(requests()).toEqual(['/api/images/abc/map', '/api/images/abc/ndvi'])
    })

    it('makes a parcel and a request from a drawn outline', async () => {
      await startDrawing()

      await act(async () => map().onDrawn({ outline, area: 5000 }))

      expect(map().drawing).toBe(false)
      expect(map().parcels).toMatchObject([{ id: 1, outline }])
      expect(posts).toEqual([{ red: 3, nir: 4, outline }])
      expect(screen.getByRole('listitem', { name: 'Parcel 1' })).toHaveTextContent('0.50 ha')
      expect(button('Draw a parcel')).toBeInTheDocument()
    })

    it('zooms the map to a parcel, and keeps the outlines in another tab', async () => {
      const { user } = await startDrawing()
      await act(async () => map().onDrawn({ outline, area: 5000 }))
      const { parcels } = map()

      await user.click(button('Zoom to parcel 1'))
      expect(map().parcelZoom).toEqual({ id: 1 })
      const first = map().parcelZoom
      await user.click(button('Zoom to parcel 1'))
      expect(map().parcelZoom).not.toBe(first)

      await user.click(tab('Layers'))
      expect(map().parcels).toBe(parcels)
    })

    it('cannot draw until the map is ready, and not after it goes', async () => {
      const { user } = await openTab(false)
      await user.click(button('Draw a parcel'))
      expect(map().drawing).toBeFalsy()
      expect(screen.getByText('The map is not ready.')).toBeInTheDocument()

      await ready()
      await user.click(button('Draw a parcel'))
      expect(map().drawing).toBe(true)
      await ready(false)
      expect(map().drawing).toBe(false)
    })

    it('cancels only the drawing for Escape, and leaves a second Escape alone', async () => {
      await startDrawing()

      // false: the event was taken, so a dialog stays open.
      let taken = false
      await act(async () => void (taken = !escape()))
      expect(taken).toBe(true)
      expect(map().drawing).toBe(false)
      expect(map().parcels).toEqual([])
      expect(escape()).toBe(true)
    })

    it('takes Escape once, also with the panel of a layer open in the tab Layers', async () => {
      const { user } = await view()
      await screen.findByTestId('map')
      await ready()
      await user.click(button('Display of abc.tif'))
      await user.click(tab('NDVI'))
      await act(async () => {})
      await user.click(button('Draw a parcel'))

      await user.keyboard('{Escape}')

      expect(map().drawing).toBe(false)
      expect(tab('NDVI')).toHaveAttribute('aria-selected', 'true')
      await user.click(tab('Layers'))
      expect(screen.getByRole('group', { name: 'Display of abc.tif' })).toBeInTheDocument()
    })

    it.each([
      ['the button', async (user: User) => user.click(button('Cancel the drawing'))],
      ['another tab', async (user: User) => user.click(tab('Layers'))],
      ['a dropped file', async () => drop(tiff())],
      ['collapsing', async (user: User) => user.click(button('Hide the sidebar'))],
    ])('cancels the drawing with %s', async (_, cancel) => {
      const { user } = await startDrawing()

      await cancel(user)

      expect(map().drawing).toBe(false)
      expect(posts).toEqual([])
    })

    // The layers cannot be changed from the tab NDVI itself. So the button of the
    // hidden tab Layers stands for any other way to lose the layer.
    it('cancels the drawing when the layer of the image is removed', async () => {
      await startDrawing()

      fireEvent.click(
        screen.getByRole('button', { name: 'Remove abc.tif from the layers', hidden: true }),
      )

      expect(map().drawing).toBe(false)
    })

    it('collapses the sidebar in a narrow window while drawing, and opens it at the end', async () => {
      narrow = true
      await startDrawing()
      expect(sidebarShown()).toBe(false)
      expect(map().drawing).toBe(true)

      await act(async () => map().onDrawn({ outline, area: 5000 }))

      expect(sidebarShown()).toBe(true)
      expect(map().drawing).toBe(false)
    })

    it('opens the sidebar again after Escape in a narrow window', async () => {
      narrow = true
      await startDrawing()

      await act(async () => void escape())

      expect(sidebarShown()).toBe(true)
      expect(map().drawing).toBe(false)
    })

    it('keeps the sidebar collapsed when the user collapses it while drawing', async () => {
      narrow = true
      const { user } = await startDrawing()
      await user.click(button('Show the sidebar'))
      expect(map().drawing).toBe(true)

      await user.click(button('Hide the sidebar'))

      expect(map().drawing).toBe(false)
      expect(sidebarShown()).toBe(false)
    })

    const show = (user: User) => user.click(button('Show the sidebar'))

    it.each([
      [
        'another tab',
        async (user: User) => {
          await show(user)
          await user.click(tab('Layers'))
        },
      ],
      ['a dropped file', async () => drop(tiff())],
      ['a lost map', async () => ready(false)],
      [
        'a removed layer',
        // By its label: a button of the collapsed sidebar has no name for a role.
        async () => fireEvent.click(screen.getByLabelText('Remove abc.tif from the layers')),
      ],
    ])('has the sidebar open after %s ends the drawing in a narrow window', async (_, end) => {
      narrow = true
      const { user } = await startDrawing()

      await end(user)

      expect(map().drawing).toBe(false)
      expect(sidebarShown()).toBe(true)
    })

    it('forgets the zoom to a parcel when the map goes', async () => {
      await startDrawing()
      await act(async () => map().onDrawn({ outline, area: 5000 }))
      fireEvent.click(button('Zoom to parcel 1'))
      expect(map().parcelZoom).toEqual({ id: 1 })

      await ready(false)

      expect(map().parcelZoom).toBeNull()
      // Without a map, there is nothing to zoom later.
      fireEvent.click(button('Zoom to parcel 1'))
      expect(map().parcelZoom).toBeNull()
    })

    it('leaves the sidebar open in a wide window', async () => {
      await startDrawing()
      expect(sidebarShown()).toBe(true)
    })

    it('keeps the parcels over a change of tab', async () => {
      const { user } = await startDrawing()
      await act(async () => map().onDrawn({ outline, area: 5000 }))

      await user.click(tab('Images'))
      await user.click(tab('NDVI'))

      expect(screen.getByRole('listitem', { name: 'Parcel 1' })).toBeInTheDocument()
      expect(posts).toHaveLength(1)
    })
  })

  it('has the sidebar next to the map, in a frame that can hold it', async () => {
    await view()

    const row = screen.getByRole('tablist').closest('header ~ div')!
    expect(row).toHaveClass('relative', 'min-h-0', 'flex-1')
    expect(row).toContainElement(screen.getByTestId('map'))
    expect(within(viewer()).getByRole('tabpanel')).toBeInTheDocument()
  })
})
