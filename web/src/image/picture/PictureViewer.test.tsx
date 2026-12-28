import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord } from '../../shared/api.ts'
import PictureViewer from './PictureViewer.tsx'

const failedText = 'The sharp picture could not be loaded.'

// The frame of every test is 700 x 700, so the large image fits it exactly.
// Three clicks on "+" from the fit scale show this area.
const zoomedUrl = '/api/images/abc/region?x=3863&y=3863&width=3254&height=3254'

function record(more: Partial<ImageRecord> = {}): ImageRecord {
  return {
    id: 'abc',
    original_name: 'scene.tif',
    uploaded_at: '2026-12-25T08:30:15.123456Z',
    file_size: 1000,
    width: 10980,
    height: 10980,
    band_count: 3,
    band_names: [],
    data_type: 'Byte',
    nodata: null,
    crs: null,
    pixel_size: null,
    bands_assumed: false,
    ...more,
  }
}

// jsdom has no ResizeObserver, no layout, no pointer capture and no object URLs.
let observers: FakeResizeObserver[]
class FakeResizeObserver {
  callback: ResizeObserverCallback
  constructor(callback: ResizeObserverCallback) {
    this.callback = callback
  }
  observe() {
    observers.push(this)
  }
  unobserve() {}
  disconnect() {
    observers = observers.filter((o) => o !== this)
  }
}

function resize(width: number, height: number) {
  act(() => {
    for (const o of observers) {
      o.callback(
        [{ contentRect: { width, height } } as ResizeObserverEntry],
        o as unknown as ResizeObserver,
      )
    }
  })
}

let fetchMock: Mock<typeof fetch>
let created: string[]
let revoked: string[]

beforeEach(() => {
  observers = []
  created = []
  revoked = []
  fetchMock = vi.fn<typeof fetch>()
  vi.stubGlobal('fetch', fetchMock)
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  URL.createObjectURL = () => {
    created.push(`blob:${created.length + 1}`)
    return created[created.length - 1]
  }
  URL.revokeObjectURL = (url) => void revoked.push(url)
  HTMLElement.prototype.setPointerCapture = () => {}
})

afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

function show(more: Partial<ImageRecord> = {}) {
  const view = render(<PictureViewer image={record(more)} />)
  resize(700, 700)
  return view
}

const picture = () => screen.getByRole<HTMLImageElement>('img', { name: 'scene.tif' })
const frame = () => picture().parentElement!
const button = (name: string) => screen.getByRole('button', { name })
const sharp = () => [...document.querySelectorAll<HTMLImageElement>('img.sharp')]

// The place of an image in the frame.
function place(img: HTMLImageElement) {
  const { left, top, width, height } = img.style
  return [left, top, width, height].map(parseFloat)
}
const width = () => place(picture())[2]

function wheel(deltaY: number, more: WheelEventInit = {}) {
  const event = new WheelEvent('wheel', {
    bubbles: true,
    cancelable: true,
    clientX: 350,
    clientY: 350,
    deltaY,
    ...more,
  })
  act(() => void frame().dispatchEvent(event))
  return event
}

const pointer = { pointerId: 1, button: 0, clientX: 300, clientY: 300 }

function zoomIn(times = 3) {
  for (let i = 0; i < times; i++) fireEvent.click(button('Zoom in'))
}

const wait = (ms = 200) => act(() => vi.advanceTimersByTimeAsync(ms))
const answer = () => Promise.resolve(new Response('webp', { status: 200 }))
const urls = () => fetchMock.mock.calls.map(([url]) => url)

// A request that the test answers later.
function deferred() {
  let resolve!: (response: Response) => void
  const promise = new Promise<Response>((r) => (resolve = r))
  return { promise, resolve }
}

describe('the picture', () => {
  it('fits the frame at the start, and stays fitted when the frame changes', () => {
    show()
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
    expect(place(picture())).toEqual([0, 0, 700, 700])
    resize(500, 300)
    expect(place(picture())).toEqual([100, 0, 300, 300])
  })

  it('keeps the zoom when the frame changes', () => {
    show()
    zoomIn(1)
    resize(500, 300)
    expect(width()).toBeCloseTo(1050)
  })

  it('has no size from the app before the frame is measured', () => {
    render(<PictureViewer image={record()} />)
    expect(picture().getAttribute('style')).toBeNull()
  })

  it('says so when it cannot be loaded', () => {
    show()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    fireEvent.error(picture())
    expect(screen.getByRole('alert')).toHaveTextContent('The picture could not be loaded.')
  })

  it('cannot be dragged by the browser', () => {
    show()
    expect(picture()).toHaveAttribute('draggable', 'false')
  })

  it('is drawn with hard pixels only above scale 1', () => {
    show({ width: 480, height: 480 })
    expect(picture()).not.toHaveClass('pixelated')
    zoomIn(1)
    expect(picture()).toHaveClass('pixelated')
  })
})

describe('the mouse wheel', () => {
  it('makes the picture larger and stops the page from scrolling', () => {
    show()
    const event = wheel(-100)
    expect(event.defaultPrevented).toBe(true)
    expect(width()).toBeCloseTo(700 * Math.exp(0.15))
  })

  it('keeps the point under the mouse in place', () => {
    show()
    wheel(-1000, { clientX: 0, clientY: 0 })
    expect(place(picture()).slice(0, 2)).toEqual([0, 0])
  })

  it.each([
    ['lines', 1, 16],
    ['pages', 2, 700],
  ])('reads a distance in %s', (_, deltaMode, pixels) => {
    show()
    wheel(-0.5, { deltaMode })
    expect(width()).toBeCloseTo(700 * Math.exp(0.5 * pixels * 0.0015))
  })

  it('changes nothing when it is turned down at the smallest zoom', () => {
    show()
    expect(wheel(100).defaultPrevented).toBe(true)
    expect(place(picture())).toEqual([0, 0, 700, 700])
  })
})

describe('dragging', () => {
  it('moves the picture until the button is released', () => {
    show()
    zoomIn(1)
    const [left, top] = place(picture())
    fireEvent.pointerDown(frame(), pointer)
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 330, clientY: 280 })
    expect(place(picture()).slice(0, 2)).toEqual([left + 30, top - 20])
    fireEvent.pointerUp(frame(), { pointerId: 1 })
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 400, clientY: 400 })
    expect(place(picture()).slice(0, 2)).toEqual([left + 30, top - 20])
  })

  it('does nothing with another mouse button', () => {
    show()
    zoomIn(1)
    const before = place(picture())
    fireEvent.pointerDown(frame(), { ...pointer, button: 2 })
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 330, clientY: 280 })
    expect(place(picture())).toEqual(before)
  })

  it('does not start on a button', () => {
    show()
    zoomIn(1)
    const before = place(picture())
    fireEvent.pointerDown(button('Zoom in'), pointer)
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 330, clientY: 280 })
    expect(place(picture())).toEqual(before)
  })

  it('has the grab cursor only when the picture can move', () => {
    show()
    expect(frame()).not.toHaveClass('movable')
    zoomIn(1)
    expect(frame()).toHaveClass('movable')
  })
})

describe('the buttons', () => {
  it('are disabled where they can do nothing', () => {
    show()
    expect(button('Zoom in')).toBeEnabled()
    expect(button('Zoom out')).toBeDisabled()
    expect(button('Fit')).toBeDisabled()
    zoomIn(30)
    expect(button('Zoom in')).toBeDisabled()
    expect(button('Zoom out')).toBeEnabled()
    expect(width()).toBe(10980 * 8)
  })

  it('zoom by 1.5 around the middle', () => {
    show()
    zoomIn(2)
    expect(width()).toBeCloseTo(700 * 2.25)
    expect(place(picture())[0]).toBeCloseTo(350 - 350 * 2.25)
    fireEvent.click(button('Zoom out'))
    expect(width()).toBeCloseTo(1050)
  })

  it('show the whole image with "Fit"', () => {
    show()
    zoomIn()
    fireEvent.click(button('Fit'))
    expect(place(picture())).toEqual([0, 0, 700, 700])
  })

  it('show the whole image with a double-click on the picture', () => {
    show()
    zoomIn()
    fireEvent.doubleClick(picture())
    expect(place(picture())).toEqual([0, 0, 700, 700])
  })

  it('zoom twice with two fast clicks on "+"', async () => {
    show()
    await userEvent.dblClick(button('Zoom in'))
    expect(width()).toBeCloseTo(700 * 2.25)
  })
})

describe('the sharp picture', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    fetchMock.mockImplementation(answer)
  })

  it('is asked for once, 200 ms after the last movement', async () => {
    show()
    zoomIn()
    await wait(199)
    expect(urls()).toEqual([])
    await wait(1)
    expect(urls()).toEqual([zoomedUrl])
  })

  it('is asked for once after many wheel events', async () => {
    show()
    for (let i = 0; i < 12; i++) {
      wheel(-100)
      await wait(50)
    }
    expect(urls()).toEqual([])
    await wait()
    expect(urls()).toHaveLength(1)
  })

  it('lies on its own area, also while the picture moves', async () => {
    show()
    zoomIn()
    await wait()
    const [img] = sharp()
    expect(img).toHaveAttribute('src', 'blob:1')
    expect(img).toHaveAttribute('alt', '')
    expect(img).toHaveAttribute('draggable', 'false')
    // It covers nothing before the browser has read it.
    expect(img).not.toHaveClass('loaded')
    fireEvent.load(img)
    expect(img).toHaveClass('loaded')

    const check = () => {
      const [left, top, w] = place(picture())
      const scale = w / 10980
      const expected = [left + 3863 * scale, top + 3863 * scale, 3254 * scale, 3254 * scale]
      place(img).forEach((value, i) => expect(value).toBeCloseTo(expected[i]))
    }
    check()
    fireEvent.pointerDown(frame(), pointer)
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 360, clientY: 350 })
    check()
    expect(picture()).toHaveAttribute('src', '/api/images/abc/preview')
  })

  it('stays until the next one is read, and then its URL is freed', async () => {
    const view = show()
    zoomIn()
    await wait()
    fireEvent.load(sharp()[0])
    zoomIn(1)
    await wait()
    expect(sharp().map((img) => img.getAttribute('src'))).toEqual(['blob:1', 'blob:2'])
    expect(revoked).toEqual([])
    fireEvent.load(sharp()[1])
    expect(sharp().map((img) => img.getAttribute('src'))).toEqual(['blob:2'])
    expect(revoked).toEqual(['blob:1'])
    view.unmount()
    expect(revoked).toEqual(['blob:1', 'blob:2'])
  })

  it('is removed when the zoom needs no sharp picture', async () => {
    show()
    zoomIn()
    await wait()
    fireEvent.click(button('Fit'))
    expect(sharp()).toEqual([])
    expect(revoked).toEqual(['blob:1'])
    await wait()
    expect(urls()).toHaveLength(1)
  })

  it('cancels a running request on a new movement and ignores a late answer', async () => {
    const late = deferred()
    fetchMock.mockImplementationOnce(() => late.promise)
    show()
    zoomIn()
    await wait()
    const signal = fetchMock.mock.calls[0][1]!.signal!
    expect(signal.aborted).toBe(false)
    zoomIn(1)
    expect(signal.aborted).toBe(true)
    await act(async () => late.resolve(new Response('late', { status: 200 })))
    expect(sharp()).toEqual([])
    expect(created).toEqual([])
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows no message for a cancelled request', async () => {
    fetchMock.mockImplementationOnce(
      (_, init) =>
        new Promise<Response>((_, reject) => {
          init!.signal!.addEventListener('abort', () =>
            reject(new DOMException('Aborted', 'AbortError')),
          )
        }),
    )
    show()
    zoomIn()
    await wait()
    fireEvent.click(button('Fit'))
    await wait()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it.each([
    ['the server answers with an error', () => Promise.resolve(new Response('{}', { status: 500 }))],
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('says so when %s, until the next success', async (_, failure) => {
    fetchMock.mockImplementationOnce(failure)
    show()
    zoomIn()
    await wait()
    expect(screen.getByRole('alert')).toHaveTextContent(failedText)
    expect(sharp()).toEqual([])
    zoomIn(1)
    expect(width()).toBeCloseTo(700 * 1.5 ** 4)
    fireEvent.pointerDown(frame(), pointer)
    fireEvent.pointerMove(frame(), { pointerId: 1, clientX: 310, clientY: 300 })
    expect(screen.getByRole('alert')).toBeInTheDocument()
    await wait()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(sharp()).toHaveLength(1)
  })

  it('says so when the browser cannot read it, and keeps the older one', async () => {
    show()
    zoomIn()
    await wait()
    fireEvent.load(sharp()[0])
    zoomIn(1)
    await wait()
    fireEvent.error(sharp()[1])
    expect(screen.getByRole('alert')).toHaveTextContent(failedText)
    expect(sharp()[0]).toHaveClass('loaded')

    zoomIn(1)
    await wait()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(sharp().map((img) => img.getAttribute('src'))).toEqual(['blob:1', 'blob:3'])
  })

  it('stays when a picture that was just replaced is read late', async () => {
    show()
    zoomIn()
    await wait()
    fireEvent.load(sharp()[0])
    zoomIn(1)
    await wait()
    const replaced = sharp()[1]
    let resolve!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise((r) => (resolve = r)))
    zoomIn(1)
    await wait()

    // In one act, so that React has not drawn the third picture yet.
    await act(async () => {
      resolve({ ok: true, blob: async () => new Blob() } as Response)
      while (created.length < 3) await Promise.resolve()
      replaced.dispatchEvent(new Event('load'))
    })
    expect(sharp().map((img) => img.getAttribute('src'))).toEqual(['blob:1', 'blob:3'])
  })

  it('is never asked for with an image of 480 pixels', async () => {
    show({ width: 480, height: 480 })
    zoomIn(30)
    await wait()
    expect(urls()).toEqual([])
  })

  it('works in StrictMode', async () => {
    render(
      <StrictMode>
        <PictureViewer image={record()} />
      </StrictMode>,
    )
    resize(700, 700)
    wheel(-800)
    await wait()
    expect(urls()).toHaveLength(1)
    expect(sharp()).toHaveLength(1)
    expect(revoked).toEqual([])
  })
})
