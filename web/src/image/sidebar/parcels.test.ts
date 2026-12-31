import { act, cleanup, renderHook } from '@testing-library/react'
import { Activity, createElement, StrictMode, type ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { Ndvi, NdviBands, Placement } from '../../shared/api.ts'
import type { Layer } from './layers.ts'
import { useParcels } from './parcels.ts'
import { firstRendering } from './rendering.ts'

const extent: [number, number, number, number] = [1000, 1000, 2000, 2000]

function placement(): Placement {
  return {
    placed: true,
    crs: 'EPSG:32651',
    source: 'geotransform',
    approximate: false,
    extent,
    min_zoom: 1,
    max_zoom: 15,
    tiles: '/t',
  }
}

function layer(id: string, more: Partial<Layer> = {}): Layer {
  return {
    image: {
      id,
      original_name: `${id}.tif`,
      uploaded_at: '2026-12-25T08:30:15Z',
      file_size: 1000,
      width: 100,
      height: 100,
      band_count: 4,
      band_names: [],
      data_type: 'UInt16',
      nodata: null,
      crs: null,
      pixel_size: null,
      bands_assumed: false,
    },
    visible: true,
    placement: placement(),
    settings: { type: 'automatic' },
    rendering: firstRendering,
    display: null,
    numbers: {},
    pending: null,
    failure: null,
    ...more,
  }
}

const named: NdviBands = {
  available: true,
  reason: null,
  bands: [1, 2, 3, 4],
  red: 3,
  nir: 4,
  confirm: false,
}
const unmarked: NdviBands = { ...named, confirm: true }
const oneBand: NdviBands = {
  available: false,
  reason: 'one_band',
  bands: [],
  red: null,
  nir: null,
  confirm: false,
}

const numbers: Ndvi = {
  mean: 0.5,
  min: 0.1,
  max: 0.9,
  stddev: 0.1,
  pixels: 10,
  valid: 10,
  classes: [0, 0, 5, 5],
  picture: null,
}

const inside: [number, number][] = [
  [1100, 1100],
  [1200, 1100],
  [1200, 1200],
]
const outside: [number, number][] = [
  [3000, 3000],
  [3100, 3000],
  [3100, 3100],
]

// The fake server: the bands of each image, and the requests for NDVI, which the
// test answers.
let bands: Record<string, NdviBands | number>
let asked: string[] // the ids of the requests for bands
interface Post {
  id: string
  body: { red: number; nir: number; outline: [number, number][] }
  signal: AbortSignal
  answer(response: Response): Promise<void>
  fail(): Promise<void>
}
let posts: Post[]
let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  bands = { a: named, b: named }
  asked = []
  posts = []
  fetchMock = vi.fn<typeof fetch>((url, init) => {
    const id = String(url).split('/')[3]
    if (init?.method !== 'POST') {
      asked.push(id)
      const answer = bands[id]
      return Promise.resolve(
        typeof answer === 'number'
          ? Response.json({}, { status: answer })
          : Response.json(answer),
      )
    }
    return new Promise<Response>((resolve, reject) => {
      posts.push({
        id,
        body: JSON.parse(String(init.body)),
        signal: init.signal!,
        answer: (response) => act(async () => resolve(response)),
        fail: () => act(async () => reject(new TypeError('Failed to fetch'))),
      })
    })
  })
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const settled = () => act(async () => {})
const one = [layer('a')] // the same list for each render

async function start(layers: Layer[] = [layer('a')], strict = false) {
  const view = renderHook((list: Layer[]) => useParcels(list), {
    initialProps: layers,
    wrapper: strict ? StrictMode : undefined,
  })
  const parcels = () => view.result.current
  const run = (change: () => void) => act(async () => change())
  const open = () => run(() => parcels().open())
  const add = (outline = inside) => run(() => parcels().add(outline, 5000))
  const update = async (list: Layer[]) => {
    view.rerender(list)
    await settled()
  }
  return { ...view, parcels, run, open, add, update }
}

const chosen = (view: Awaited<ReturnType<typeof start>>) => view.parcels().chosen?.image.id
const results = (view: Awaited<ReturnType<typeof start>>, parcel = 1) =>
  view.parcels().results[parcel] ?? []
const values = (view: Awaited<ReturnType<typeof start>>, parcel = 1) =>
  results(view, parcel).map((r) => [r.name, r.value])
const ok = (more: Partial<Ndvi> = {}) => Response.json({ ...numbers, ...more })

describe('the bands', () => {
  it('asks for nothing before the tab is opened', async () => {
    const view = await start()
    await settled()
    expect(fetchMock).not.toHaveBeenCalled()
    expect(chosen(view)).toBeUndefined()

    await view.open()
    expect(asked).toEqual(['a'])
  })

  it('asks only for placed layers, once each, also for a new one', async () => {
    const view = await start([layer('a'), layer('x', { placement: 'loading' })])
    await view.open()
    expect(asked).toEqual(['a'])

    await view.update([layer('b'), layer('a'), layer('x')])
    expect(asked).toEqual(['a', 'b', 'x'])
  })

  it('takes the named bands at once, and waits for a confirmation otherwise', async () => {
    bands.a = unmarked
    const view = await start()
    await view.open()
    await view.add()
    expect(view.parcels().bands).toMatchObject({ red: 3, nir: 4, used: null })
    expect(posts).toHaveLength(0)

    await view.run(() => view.parcels().useBands())
    expect(posts.map((p) => [p.body.red, p.body.nir])).toEqual([[3, 4]])
  })

  it('uses nothing while a field is empty', async () => {
    bands.a = { ...unmarked, red: null, nir: null }
    const view = await start()
    await view.open()
    await view.add()
    await view.run(() => view.parcels().pickBand('red', 1))
    await view.run(() => view.parcels().useBands())
    expect(posts).toHaveLength(0)
    expect(view.parcels().bands!.used).toBeNull()

    await view.run(() => view.parcels().pickBand('nir', 2))
    await view.run(() => view.parcels().useBands())
    expect(posts.map((p) => [p.body.red, p.body.nir])).toEqual([[1, 2]])
  })

  it('says the reason of a layer that cannot be measured', async () => {
    bands = { a: oneBand, b: { ...oneBand, reason: 'no_nir' } }
    bands.c = { ...oneBand, reason: 'no_position' }
    bands.d = 500
    const layers = [
      layer('a'),
      layer('b'),
      layer('c'),
      layer('d'),
      layer('e', { placement: { placed: false, reason: 'no_crs' } }),
      layer('f', { placement: 'loading' }),
    ]
    const view = await start(layers)
    await view.open()

    expect(layers.map((l) => view.parcels().reasonOf(l))).toEqual([
      'NDVI needs a red and a near infrared band. This image has 1 band.',
      'This image has no near infrared band.',
      'NDVI needs an exact position on the map.',
      'The bands could not be loaded.',
      'No CRS detected',
      'Loading…',
    ])
    expect(view.parcels().failed).toBe(true)
  })

  it('asks again after a failure, when asked to', async () => {
    bands.a = 500
    const view = await start()
    await view.open()
    expect(chosen(view)).toBeUndefined()

    bands.a = named
    await view.run(() => view.parcels().retryBands())
    expect(asked).toEqual(['a', 'a'])
    expect(chosen(view)).toBe('a')
    expect(view.parcels().failed).toBe(false)
  })
})

// The server calculates one at a time, and a browser has few connections.
describe('the requests for results', () => {
  // Sent and not ended. An aborted or answered request does not count.
  const answered = new Set<Post>()
  const running = () => posts.filter((p) => !p.signal.aborted && !answered.has(p))
  async function end(post: Post, how: Promise<void>) {
    answered.add(post)
    await how
  }

  async function three(layers = [layer('a'), layer('b')]) {
    const view = await start(layers)
    await view.open()
    await view.add()
    await view.add()
    await view.add()
    return view
  }

  it('run one at a time, and the next starts after an answer or a failure', async () => {
    const view = await three()
    expect(posts).toHaveLength(1)
    expect([1, 2, 3].map((n) => values(view, n)[0][1])).toEqual(['loading', 'loading', 'loading'])

    await end(posts[0], posts[0].answer(ok()))
    expect(running()).toHaveLength(1)
    await end(posts[1], posts[1].answer(Response.json({}, { status: 500 })))
    expect(running()).toHaveLength(1)
    await end(posts[2], posts[2].fail())
    expect(posts).toHaveLength(3)

    // A new try waits in the same way.
    await view.add()
    await view.run(() => view.parcels().retry(2, results(view, 2)[0]))
    expect(posts).toHaveLength(4)
    await end(posts[3], posts[3].answer(ok()))
    expect(posts).toHaveLength(5)
    expect(running()).toHaveLength(1)
  })

  it('start the next one when the parcel of the running one is removed', async () => {
    const view = await three()
    await view.run(() => view.parcels().remove(1))

    expect(posts.map((p) => p.signal.aborted)).toEqual([true, false])
  })

  it('do not end the running one when the parcel of a waiting one is removed', async () => {
    const view = await three()
    await view.run(() => view.parcels().remove(2))
    expect(posts.map((p) => p.signal.aborted)).toEqual([false])

    await posts[0].answer(ok())
    expect(posts).toHaveLength(2)
    expect(values(view, 3)).toEqual([['a.tif', 'loading']])
  })

  it('start one of another layer when the layer of the running one is removed', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.add()
    await view.run(() => view.parcels().choose('b'))
    expect(posts.map((p) => p.id)).toEqual(['a'])

    await view.update([layer('b')])
    expect(posts.map((p) => [p.id, p.signal.aborted])).toEqual([
      ['a', true],
      ['b', false],
    ])
  })

  it('start again with one after new bands', async () => {
    const view = await three()
    await view.run(() => view.parcels().pickBand('red', 1))
    await view.run(() => view.parcels().useBands())

    expect(posts.map((p) => [p.body.red, p.signal.aborted])).toEqual([
      [3, true],
      [1, false],
    ])
  })

  it('do not hold back the requests for bands', async () => {
    const view = await three([layer('a')])
    await view.update([layer('a'), layer('b')])
    expect(asked).toEqual(['a', 'b'])
  })
})

describe('the chosen image', () => {
  it('is the top one that can be measured, also when its answer comes later', async () => {
    bands = { x: oneBand, b: named, c: named }
    const top = layer('x', { placement: 'loading' })
    const view = await start([top, layer('b'), layer('c')])
    await view.open()
    // The layer above can still be the one.
    expect(chosen(view)).toBeUndefined()
    expect(view.parcels().waiting).toBe(true)

    await view.update([layer('x'), layer('b'), layer('c')])
    expect(chosen(view)).toBe('b')
    expect(view.parcels().waiting).toBe(false)
  })

  it('stays after a new layer and a new order', async () => {
    const view = await start([layer('a')])
    await view.open()
    await view.update([layer('b'), layer('a')])
    expect(chosen(view)).toBe('a')
    await view.update([layer('a'), layer('b')])
    expect(chosen(view)).toBe('a')
    await view.run(() => view.parcels().choose('b'))
    expect(chosen(view)).toBe('b')
  })

  it('is the next one after a removal, else one from the top', async () => {
    bands = { a: named, b: named, c: named }
    const view = await start([layer('a'), layer('b'), layer('c')])
    await view.open()
    await view.run(() => view.parcels().choose('b'))

    await view.update([layer('a'), layer('c')])
    expect(chosen(view)).toBe('c')
    await view.update([layer('a')])
    expect(chosen(view)).toBe('a')
    await view.update([])
    expect(chosen(view)).toBeUndefined()
    await view.update([layer('b')])
    expect(chosen(view)).toBe('b')
  })
})

describe('the parcels', () => {
  it('asks for a new parcel, and gets its result', async () => {
    const view = await start()
    await view.open()
    await view.add()

    expect(view.parcels().shapes).toEqual([{ id: 1, outline: inside, area: 5000 }])
    expect(posts.map((p) => [p.id, p.body])).toEqual([['a', { red: 3, nir: 4, outline: inside }]])
    expect(values(view)).toEqual([['a.tif', 'loading']])

    await posts[0].answer(ok())
    expect(results(view)[0]).toMatchObject({ value: numbers, open: true })
  })

  it('asks once in StrictMode, and gets the answer', async () => {
    const view = await start([layer('a')], true)
    await view.open()
    await view.add()
    const running = posts.filter((p) => !p.signal.aborted)
    expect(running).toHaveLength(1)

    await running[0].answer(ok())
    expect(values(view)).toEqual([['a.tif', numbers]])
  })

  // StrictMode ends the effects only at the start, when nothing runs yet. A
  // hidden Activity ends them later, and keeps the state.
  it('asks again for what was running when its effects start again', async () => {
    let mode: 'visible' | 'hidden' = 'visible'
    function Hideable({ children }: { children: ReactNode }) {
      const props = { mode, children }
      return createElement(Activity, props)
    }
    const view = renderHook(() => useParcels(one), { wrapper: Hideable })
    await act(async () => view.result.current.open())
    await act(async () => view.result.current.add(inside, 5000))
    expect(posts).toHaveLength(1)

    mode = 'hidden'
    view.rerender()
    await settled()
    expect(posts[0].signal.aborted).toBe(true)
    mode = 'visible'
    view.rerender()
    await settled()

    expect(posts).toHaveLength(2)
    expect(posts[1].signal.aborted).toBe(false)
  })

  it('never uses a number again', async () => {
    const view = await start()
    await view.open()
    await view.add()
    await view.add()
    await view.run(() => view.parcels().remove(2))
    await view.add()
    expect(view.parcels().shapes.map((s) => s.id)).toEqual([1, 3])
  })

  it('does not send a parcel that does not touch the image', async () => {
    const view = await start()
    await view.open()
    await view.add(outside)

    expect(posts).toHaveLength(0)
    expect(values(view)).toEqual([['a.tif', 'outside']])
  })

  it('keeps the results of two images side by side, and opens the newest', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.add()
    await posts[0].answer(ok({ mean: 0.1 }))
    await view.run(() => view.parcels().choose('b'))

    expect(posts.map((p) => p.id)).toEqual(['a', 'b'])
    await posts[1].answer(ok({ mean: 0.2 }))
    expect(results(view).map((r) => [r.image, r.open])).toEqual([
      ['a', false],
      ['b', true],
    ])

    // Both are there: nothing is calculated again.
    await view.run(() => view.parcels().choose('a'))
    expect(posts).toHaveLength(2)

    await view.run(() => view.parcels().toggle(1, 'a'))
    expect(results(view).map((r) => r.open)).toEqual([true, true])
    await view.run(() => view.parcels().toggle(1, 'b'))
    expect(results(view).map((r) => r.open)).toEqual([true, false])
  })

  it('calculates the missing results of all parcels for another image', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.add()
    await view.add()
    await view.run(() => view.parcels().choose('b'))
    // One at a time: each answer starts the next one.
    const aborted: boolean[] = []
    for (let i = 0; i < 4; i++) {
      aborted.push(posts[i].signal.aborted)
      await posts[i].answer(ok())
    }

    expect(posts.map((p) => p.id)).toEqual(['a', 'a', 'b', 'b'])
    // The requests of the other image go on.
    expect(aborted).toEqual([false, false, false, false])
  })

  it('replaces only the results of an image for its new bands, not with an old answer', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.add()
    // The result of b waits for the one of a.
    await view.run(() => view.parcels().choose('b'))
    await view.run(() => view.parcels().choose('a'))

    await view.run(() => view.parcels().pickBand('red', 1))
    // Nothing before "Use these bands".
    expect(posts).toHaveLength(1)
    await view.run(() => view.parcels().useBands())

    // b was asked for first, so it is next.
    expect(posts.map((p) => p.id)).toEqual(['a', 'b'])
    await posts[1].answer(ok({ mean: 0.2 }))

    expect(posts).toHaveLength(3)
    expect(posts[2].body.red).toBe(1)
    expect(posts[0].signal.aborted).toBe(true)
    await posts[2].answer(ok({ mean: 0.7 }))
    await posts[0].answer(ok({ mean: 0.3 }))
    expect(results(view).map((r) => [r.image, (r.value as Ndvi).mean])).toEqual([
      ['a', 0.7],
      ['b', 0.2],
    ])
  })

  it('waits for "Use these bands" for an image whose fields were changed', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.run(() => view.parcels().pickBand('red', 1))
    await view.run(() => view.parcels().choose('b'))
    await view.add()
    await view.run(() => view.parcels().choose('a'))

    // Not with the bands 3 and 4, while the fields show 1 and 4.
    expect(posts.map((p) => p.id)).toEqual(['b'])
    await posts[0].answer(ok())
    await view.run(() => view.parcels().useBands())
    expect(posts.map((p) => [p.id, p.body.red])).toEqual([
      ['b', 3],
      ['a', 1],
    ])
  })

  it('takes no late answer for a removed parcel', async () => {
    const view = await start()
    await view.open()
    await view.add()
    await view.run(() => view.parcels().remove(1))

    expect(posts[0].signal.aborted).toBe(true)
    await posts[0].answer(ok())
    expect(view.parcels().shapes).toEqual([])
    expect(view.parcels().results).toEqual({})
  })

  it('takes no late answer for a removed layer, and keeps the results that it has', async () => {
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.add()
    await posts[0].answer(ok())
    await view.add()

    await view.update([layer('b')])
    expect(posts[1].signal.aborted).toBe(true)
    await posts[1].answer(ok({ mean: 0.9 }))

    // The name stays with the result.
    expect(values(view, 1)[0]).toEqual(['a.tif', numbers])
    expect(values(view, 2)).toEqual([['b.tif', 'loading']])
  })

  it('asks again for a result that was lost, when its layer comes again', async () => {
    const view = await start()
    await view.open()
    await view.add()
    await view.update([])
    expect(results(view)).toEqual([])

    await view.update([layer('a')])
    expect(posts).toHaveLength(2)
    expect(asked).toEqual(['a'])
  })

  it.each([
    [400, 'This parcel is too large. The limit for this image is about 40000 hectares.'],
    [422, 'NDVI is not available for this image.'],
    [404, 'Image not found.'],
  ])('shows the text of a %i, and has no new try', async (status, error) => {
    const view = await start()
    await view.open()
    await view.add()
    await posts[0].answer(Response.json({ error }, { status }))

    expect(values(view)).toEqual([['a.tif', { message: error, retry: false }]])
  })

  const failure = { message: 'The NDVI could not be calculated. Please try again.', retry: true }

  it.each([
    ['a 500 without a text', (post: Post) => post.answer(Response.json({}, { status: 500 }))],
    ['a network error', (post: Post) => post.fail()],
  ])('can try again after %s', async (_, end) => {
    const view = await start()
    await view.open()
    await view.add()
    await end(posts[0])
    expect(values(view)).toEqual([['a.tif', failure]])
    expect(posts).toHaveLength(1)

    await view.run(() => view.parcels().retry(1, results(view)[0]))
    expect(values(view)).toEqual([['a.tif', 'loading']])
    await posts[1].answer(ok())
    expect(values(view)).toEqual([['a.tif', numbers]])
  })

  it('shows the text of a 500, and has a new try', async () => {
    const error = 'The server needed too long for this file.'
    const view = await start()
    await view.open()
    await view.add()
    await posts[0].answer(Response.json({ error }, { status: 500 }))

    expect(values(view)).toEqual([['a.tif', { message: error, retry: true }]])
  })

  it('has no new try after a failure below 500 without a text', async () => {
    const view = await start()
    await view.open()
    await view.add()
    await posts[0].answer(Response.json({}, { status: 413 }))

    expect(values(view)).toEqual([['a.tif', { ...failure, retry: false }]])
  })

  it('ends all requests when it is removed', async () => {
    const signals: AbortSignal[] = []
    fetchMock.mockImplementation((url, init) => {
      signals.push(init!.signal!)
      return String(url).includes('/a/') && init?.method !== 'POST'
        ? Promise.resolve(Response.json(named))
        : new Promise(() => {})
    })
    const view = await start([layer('a'), layer('b')])
    await view.open()
    await view.run(() => view.parcels().choose('a'))
    await view.add()
    // The bands of b and the NDVI of the parcel are still running.
    expect(signals).toHaveLength(3)

    view.unmount()

    expect(signals.slice(1).map((s) => s.aborted)).toEqual([true, true])
  })
})
