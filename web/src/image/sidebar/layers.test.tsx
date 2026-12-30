import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord, Placement } from '../../shared/api.ts'
import { firstLight, type Draft } from './display.ts'
import { useLayers } from './layers.ts'
import { firstRendering } from './rendering.ts'

function record(id: string): ImageRecord {
  return {
    id,
    original_name: `${id}.tif`,
    uploaded_at: '2026-12-25T08:30:15Z',
    file_size: 1000,
    width: 480,
    height: 480,
    band_count: 1,
    band_names: [],
    data_type: 'uint8',
    nodata: null,
    crs: null,
    pixel_size: null,
    bands_assumed: false,
  }
}

const notPlaced: Placement = { placed: false, reason: 'outside_map' }
const answer = () => Response.json(notPlaced)

interface Request {
  url: string
  signal: AbortSignal
  answer(response: Response): Promise<void>
  fail(): Promise<void>
}

let requests: Request[]
// false: a request does not fail when it is aborted, so its answer comes late.
let abortFails: boolean
let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  requests = []
  abortFails = true
  // Like fetch: an aborted request fails.
  fetchMock = vi.fn<typeof fetch>(
    (url, init) =>
      new Promise<Response>((resolve, reject) => {
        const signal = init!.signal!
        if (abortFails) signal.addEventListener('abort', () => reject(signal.reason))
        requests.push({
          url: String(url),
          signal,
          answer: (response) => act(async () => resolve(response)),
          fail: () => act(async () => reject(new TypeError('Failed to fetch'))),
        })
      }),
  )
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

const show = () => renderHook(() => useLayers(record('a')))
const ids = (result: ReturnType<typeof show>['result']) =>
  result.current.layers.map((layer) => layer.image.id)
const urls = () => requests.map((request) => request.url)

// The layers [a, b, c], top first.
function showThree() {
  const hook = show()
  act(() => hook.result.current.add(record('c')))
  act(() => hook.result.current.add(record('b')))
  act(() => hook.result.current.move('a', 'b'))
  expect(ids(hook.result)).toEqual(['a', 'b', 'c'])
  return hook
}

describe('useLayers', () => {
  it('starts with the first image and asks for its position once', () => {
    const { result, rerender } = show()
    rerender()

    expect(result.current.layers).toEqual([
      {
        image: record('a'),
        visible: true,
        placement: 'loading',
        settings: { type: 'automatic' },
        rendering: firstRendering,
        display: null,
        numbers: {},
        pending: null,
        failure: null,
      },
    ])
    expect(urls()).toEqual(['/api/images/a/map'])
  })

  it('keeps the answer of the server', async () => {
    const { result } = show()
    await requests[0].answer(answer())

    expect(result.current.layers[0].placement).toEqual(notPlaced)
  })

  it('adds a new image on top, only once', () => {
    const { result } = show()
    act(() => result.current.add(record('b')))
    expect(ids(result)).toEqual(['b', 'a'])
    const before = result.current.layers

    act(() => result.current.add(record('b')))
    act(() => result.current.add(record('a')))

    expect(result.current.layers).toBe(before)
    expect(urls()).toEqual(['/api/images/a/map', '/api/images/b/map'])
  })

  it('moves a layer to the place of another one', () => {
    const { result } = showThree()

    act(() => result.current.move('c', 'a'))
    expect(ids(result)).toEqual(['c', 'a', 'b'])

    act(() => result.current.move('c', 'b'))
    expect(ids(result)).toEqual(['a', 'b', 'c'])

    act(() => result.current.move('a', 'c'))
    expect(ids(result)).toEqual(['b', 'c', 'a'])
    expect(requests).toHaveLength(3)
  })

  it('hides and shows a layer', () => {
    const { result } = show()

    act(() => result.current.setVisible('a', false))
    expect(result.current.layers[0].visible).toBe(false)

    act(() => result.current.setVisible('a', true))
    expect(result.current.layers[0].visible).toBe(true)
  })

  it('ignores the failure of an aborted request, for the same image added again', async () => {
    const { result } = show()
    act(() => result.current.add(record('b')))

    await act(async () => {
      result.current.remove('b')
      result.current.add(record('b'))
    })

    expect(requests).toHaveLength(3)
    expect(result.current.layers[0].placement).toBe('loading')
    await requests[2].answer(answer())
    expect(result.current.layers[0].placement).toEqual(notPlaced)
  })

  it('ignores a late, good answer to an aborted request', async () => {
    abortFails = false
    const { result } = show()
    act(() => result.current.add(record('b')))
    await act(async () => {
      result.current.remove('b')
      result.current.add(record('b'))
    })

    await requests[1].answer(answer())

    expect(result.current.layers[0].placement).toBe('loading')
  })

  it('aborts the request of a removed layer, and ignores a late answer', async () => {
    const { result } = show()
    act(() => result.current.add(record('b')))

    act(() => result.current.remove('b'))
    expect(requests[1].signal.aborted).toBe(true)
    expect(requests[0].signal.aborted).toBe(false)
    expect(ids(result)).toEqual(['a'])
    await requests[1].answer(answer())
    expect(ids(result)).toEqual(['a'])

    // Added again, it waits for the new request and not for the old one.
    act(() => result.current.add(record('b')))
    expect(urls()).toEqual(['/api/images/a/map', '/api/images/b/map', '/api/images/b/map'])
    expect(result.current.layers[0].placement).toBe('loading')
  })

  // The header of the viewer is about the first image, also without its layer.
  it('lets the request of the removed first image finish, for the header only', async () => {
    const { result } = show()
    expect(result.current.firstPlacement).toBeNull()

    act(() => result.current.remove('a'))
    expect(requests[0].signal.aborted).toBe(false)
    await requests[0].answer(answer())

    expect(result.current.firstPlacement).toEqual(notPlaced)
    expect(ids(result)).toEqual([])
    // Added again after the answer, it asks again.
    act(() => result.current.add(record('a')))
    expect(urls()).toEqual(['/api/images/a/map', '/api/images/a/map'])
  })

  it('gives the running request to the first image when it is added again', async () => {
    const { result } = show()
    act(() => result.current.remove('a'))
    act(() => result.current.add(record('a')))
    expect(requests).toHaveLength(1)

    await requests[0].answer(answer())

    expect(result.current.layers[0].placement).toEqual(notPlaced)
  })

  it('keeps the last real answer for the first image', async () => {
    const { result } = show()
    await requests[0].answer(answer())

    for (const end of [
      () => requests.at(-1)!.fail(),
      () => requests.at(-1)!.answer(Response.json({}, { status: 404 })),
    ]) {
      act(() => result.current.remove('a'))
      act(() => result.current.add(record('a')))
      expect(result.current.firstPlacement).toEqual(notPlaced)
      await end()
      expect(result.current.firstPlacement).toEqual(notPlaced)
    }
    expect(requests).toHaveLength(3)
  })

  it('keeps the request of the first image when it is removed and added in one go', async () => {
    const { result } = show()

    act(() => {
      result.current.remove('a')
      result.current.add(record('a'))
    })
    expect(requests).toHaveLength(1)
    expect(requests[0].signal.aborted).toBe(false)
    await requests[0].answer(answer())

    expect(result.current.layers[0].placement).toEqual(notPlaced)
    expect(result.current.firstPlacement).toEqual(notPlaced)
  })

  it.each(['a', 'b'])('asks again for the failed layer %s when it is added again', async (id) => {
    const { result } = showThree()
    const at = () => result.current.layers.find((layer) => layer.image.id === id)!
    const request = requests.find((request) => request.url === `/api/images/${id}/map`)!
    await request.fail()
    expect(at().placement).toBe('failed')

    act(() => result.current.add(record(id)))

    expect(ids(result)).toEqual(['a', 'b', 'c'])
    expect(at().placement).toBe('loading')
    expect(requests).toHaveLength(4)
    expect(requests[3].url).toBe(`/api/images/${id}/map`)
    await requests[3].answer(answer())
    expect(at().placement).toEqual(notPlaced)
  })

  it('does not ask again for a layer that was not found', async () => {
    const { result } = show()
    await requests[0].answer(Response.json({}, { status: 404 }))

    act(() => result.current.add(record('a')))

    expect(result.current.layers[0].placement).toBe('not found')
    expect(requests).toHaveLength(1)
  })

  it('aborts the request of the removed first image with the viewer', () => {
    const { result, unmount } = show()
    act(() => result.current.remove('a'))

    unmount()

    expect(requests[0].signal.aborted).toBe(true)
  })

  it.each([
    [404, 'not found'],
    [500, 'failed'],
  ])('reads status %i as "%s"', async (status, placement) => {
    const { result } = show()
    await requests[0].answer(Response.json({ error: 'x' }, { status }))

    expect(result.current.layers[0].placement).toBe(placement)
  })

  it('reads a failed request as "failed"', async () => {
    const { result } = show()
    await requests[0].fail()

    expect(result.current.layers[0].placement).toBe('failed')
  })

  it('aborts all requests when it is removed, without a word on the console', async () => {
    const error = vi.spyOn(console, 'error')
    const warn = vi.spyOn(console, 'warn')
    const { result, unmount } = show()
    act(() => result.current.add(record('b')))

    unmount()
    await act(async () => {})

    expect(requests.map((request) => request.signal.aborted)).toEqual([true, true])
    expect(error).not.toHaveBeenCalled()
    expect(warn).not.toHaveBeenCalled()
  })

  it('asks again after the double start of StrictMode', async () => {
    const { result } = renderHook(() => useLayers(record('a')), { reactStrictMode: true })
    const running = requests.filter((request) => !request.signal.aborted)
    expect(running).toHaveLength(1)

    await running[0].answer(answer())
    expect(result.current.layers[0].placement).toEqual(notPlaced)
  })
})

describe('the display of a layer', () => {
  const draft: Draft = { type: 'grey', bands: [1], range: 'fixed', ranges: [[0, 10]] }
  const grey = { draft, rendering: firstRendering }
  const chosen = { ...grey, codeColours: { 2: { 5: '#123456' } }, light: { ...firstLight, z: 3 } }
  const faded = { ...firstRendering, opacity: 40, contrast: 20 }
  const none: Draft = { type: 'automatic', bands: [], range: 'percent', ranges: [] }
  const settings = { type: 'grey', band: 1, range: 'fixed', ranges: [[0, 10]] }
  const drawn = { tiles: '/api/images/b/tiles/{z}/{x}/{y}?v=1&type=grey', legend: null }
  const numbers = { min: 1, max: 9, mean: 5, stddev: 2, low: 2, high: 8, codes: null }
  const layerOf = (result: ReturnType<typeof show>['result'], id: string) =>
    result.current.layers.find((layer) => layer.image.id === id)!
  const automatic = { settings: { type: 'automatic' }, display: null, pending: null, failure: null }

  // Answers the requests for the numbers and then for the display.
  async function answerDisplay() {
    await requests.at(-1)!.answer(Response.json(numbers))
    await requests.at(-1)!.answer(Response.json(drawn))
  }

  it('is automatic for a new layer, and changes for one layer only', async () => {
    const { result } = showThree()
    expect(layerOf(result, 'a')).toMatchObject(automatic)

    act(() => result.current.applyDisplay('b', grey))
    expect(layerOf(result, 'b')).toMatchObject({ ...automatic, pending: grey })
    await answerDisplay()

    expect(layerOf(result, 'b')).toMatchObject({ settings, display: drawn, pending: null })
    expect(layerOf(result, 'a')).toMatchObject(automatic)
    expect(layerOf(result, 'c')).toMatchObject(automatic)
  })

  it('keeps the display after a failure, until the next change', async () => {
    const { result } = showThree()

    act(() => result.current.applyDisplay('b', grey))
    await requests.at(-1)!.fail()

    expect(layerOf(result, 'b')).toMatchObject({
      ...automatic,
      failure: 'This display could not be made. Please try again.',
    })
    act(() => result.current.applyDisplay('b', grey))
    expect(layerOf(result, 'b').failure).toBeNull()
  })

  it('gets both displays of two layers whose requests run at the same time', async () => {
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', grey))
    const first = requests.at(-1)!
    act(() => result.current.applyDisplay('c', grey))
    const second = requests.at(-1)!

    expect(first.signal.aborted).toBe(false)
    await second.answer(Response.json(numbers))
    const displayOfC = requests.at(-1)!
    await first.answer(Response.json(numbers))
    const displayOfB = requests.at(-1)!
    await displayOfB.answer(Response.json(drawn))
    await displayOfC.answer(Response.json({ ...drawn, tiles: '/c' }))

    expect(layerOf(result, 'b')).toMatchObject({ settings, display: drawn, pending: null })
    expect(layerOf(result, 'c')).toMatchObject({
      settings,
      display: { ...drawn, tiles: '/c' },
      pending: null,
    })
  })

  it('never gives an old answer to a layer that is removed and added again', async () => {
    abortFails = false
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', grey))
    const old = requests.at(-1)!

    act(() => result.current.remove('b'))
    expect(old.signal.aborted).toBe(true)
    act(() => result.current.add(record('b')))
    await old.answer(Response.json(numbers))

    expect(layerOf(result, 'b')).toMatchObject({ ...automatic, numbers: {} })
    expect(urls().filter((url) => url.includes('/display?'))).toEqual([])
  })

  it('keeps the code colours and the light of a change, also of another type', async () => {
    const { result } = showThree()

    act(() => result.current.applyDisplay('b', chosen))

    const kept = { codeColours: chosen.codeColours, light: chosen.light }
    expect(layerOf(result, 'b')).toMatchObject({ ...kept, pending: chosen })
    await answerDisplay()
    expect(layerOf(result, 'b')).toMatchObject({ ...kept, settings, pending: null })

    act(() => result.current.applyDisplay('b', { ...chosen, draft: none }))
    expect(layerOf(result, 'b')).toMatchObject({ ...automatic, ...kept })
  })

  it('replaces the change that is loading with a new one', async () => {
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', grey))
    await requests.at(-1)!.answer(Response.json(numbers))
    const first = requests.at(-1)!

    act(() => result.current.applyDisplay('b', { ...grey, draft: { ...draft, ranges: [[0, 5]] } }))
    await act(async () => {})

    expect(first.signal.aborted).toBe(true)
    expect(layerOf(result, 'b').pending?.draft.ranges).toEqual([[0, 5]])
    expect(urls().at(-1)).toMatch(/min=0&max=5$/)
  })

  it('gives automatic with Reset, stops the request, and forgets the choices', async () => {
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', chosen))
    await requests.at(-1)!.answer(Response.json(numbers))
    const running = requests.at(-1)!

    act(() => result.current.resetDisplay('b'))

    expect(running.signal.aborted).toBe(true)
    expect(layerOf(result, 'b')).toMatchObject(automatic)
    expect(layerOf(result, 'b').codeColours).toBeUndefined()
    expect(layerOf(result, 'b').light).toBeUndefined()
  })

  // Puts the grey display on the map of the layer b.
  async function showGrey(result: ReturnType<typeof show>['result']) {
    act(() => result.current.applyDisplay('b', grey))
    await answerDisplay()
  }

  it.each([
    ['the automatic display', none],
    ['a display', draft],
  ])('changes only the rendering of %s at once, without a request', async (name, of) => {
    const { result } = showThree()
    if (name === 'a display') await showGrey(result)
    const before = layerOf(result, 'b')
    const asked = requests.length

    await act(async () => result.current.applyDisplay('b', { draft: of, rendering: faded }))

    const layer = layerOf(result, 'b')
    expect(layer).toMatchObject({ rendering: faded, pending: null })
    expect(layer.settings).toEqual(before.settings)
    expect(layer.display).toBe(before.display)
    expect(requests).toHaveLength(asked)
    expect(layerOf(result, 'a').rendering).toBe(firstRendering)
  })

  it('keeps hidden code colours and light at once, without a request', async () => {
    const { result } = showThree()
    await showGrey(result)
    const asked = requests.length

    await act(async () => result.current.applyDisplay('b', chosen))

    expect(layerOf(result, 'b')).toMatchObject({
      codeColours: chosen.codeColours,
      light: chosen.light,
      pending: null,
    })
    expect(requests).toHaveLength(asked)
  })

  it('removes the message of a failure with a change that needs no request', async () => {
    const { result } = showThree()
    await showGrey(result)
    const other = { ...grey, draft: { ...draft, ranges: [[0, 5] as [number, number]] } }
    await act(async () => result.current.applyDisplay('b', other))
    expect(urls().at(-1)).toMatch(/min=0&max=5$/)
    await requests.at(-1)!.fail()
    expect(layerOf(result, 'b').failure).not.toBeNull()
    const asked = requests.length

    await act(async () => result.current.applyDisplay('b', { draft, rendering: faded }))

    expect(layerOf(result, 'b')).toMatchObject({ rendering: faded, failure: null, pending: null })
    expect(requests).toHaveLength(asked)
  })

  it('changes the display and the rendering in the same update', async () => {
    const seen: string[] = []
    const { result } = renderHook(() => {
      const layers = useLayers(record('a'))
      const layer = layers.layers[0]
      seen.push(`${layer.settings.type} ${layer.rendering.opacity}`)
      return layers
    })

    act(() => result.current.applyDisplay('a', { draft, rendering: faded }))
    await requests.at(-1)!.answer(Response.json(numbers))
    expect(layerOf(result, 'a').rendering).toBe(firstRendering)
    await requests.at(-1)!.answer(Response.json(drawn))

    expect(layerOf(result, 'a')).toMatchObject({ settings, rendering: faded })
    expect([...new Set(seen)]).toEqual(['automatic 100', 'grey 40'])
  })

  it('keeps the old display and rendering after a failure', async () => {
    const { result } = showThree()

    act(() => result.current.applyDisplay('b', { draft, rendering: faded }))
    await requests.at(-1)!.answer(Response.json(numbers))
    await requests.at(-1)!.fail()

    expect(layerOf(result, 'b')).toMatchObject({ ...automatic, failure: expect.any(String) })
    expect(layerOf(result, 'b').rendering).toBe(firstRendering)
  })

  it('replaces the loading change with the draft of the loading change', async () => {
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', grey))
    await requests.at(-1)!.answer(Response.json(numbers))
    const first = requests.at(-1)!

    act(() => result.current.applyDisplay('b', { draft, rendering: faded }))
    await act(async () => {})

    expect(first.signal.aborted).toBe(true)
    expect(urls().at(-1)).toMatch(/min=0&max=10$/)
    expect(layerOf(result, 'b').pending).toMatchObject({ draft, rendering: faded })
    expect(layerOf(result, 'b').rendering).toBe(firstRendering)
  })

  // The map is about to show the loading change, so the old draft must be asked for.
  it('replaces the loading change with the draft of the map, with a request', async () => {
    const { result } = showThree()
    await showGrey(result)
    const other = { ...grey, draft: { ...draft, ranges: [[0, 5] as [number, number]] } }
    await act(async () => result.current.applyDisplay('b', other))
    expect(urls().at(-1)).toMatch(/min=0&max=5$/)
    const first = requests.at(-1)!
    const asked = requests.length

    await act(async () => result.current.applyDisplay('b', { draft, rendering: faded }))

    expect(first.signal.aborted).toBe(true)
    expect(requests).toHaveLength(asked + 1)
    expect(urls().at(-1)).toMatch(/min=0&max=10$/)
    expect(layerOf(result, 'b').pending).toMatchObject({ draft, rendering: faded })
    expect(layerOf(result, 'b').rendering).toBe(firstRendering)
  })

  it('gives the start values with Reset, and when the layer is added again', async () => {
    const { result } = showThree()
    act(() => result.current.applyDisplay('b', { draft: none, rendering: faded }))

    act(() => result.current.resetDisplay('b'))
    expect(layerOf(result, 'b').rendering).toEqual(firstRendering)

    act(() => result.current.applyDisplay('b', { draft: none, rendering: faded }))
    act(() => result.current.remove('b'))
    act(() => result.current.add(record('b')))
    expect(layerOf(result, 'b').rendering).toEqual(firstRendering)
  })
})
