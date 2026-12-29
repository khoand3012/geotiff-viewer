import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import DisplayPanel from './DisplayPanel.tsx'
import type { Layer } from './layers.ts'

const image: ImageRecord = {
  id: 'abc',
  original_name: 'river.tif',
  uploaded_at: '2026-12-25T08:30:15Z',
  file_size: 1000,
  width: 480,
  height: 320,
  band_count: 4,
  band_names: ['blue', 'green', 'red', ''],
  data_type: 'UInt16',
  nodata: null,
  crs: null,
  pixel_size: null,
  bands_assumed: false,
}

// Each band has its own numbers.
const numbers = (band: number, more: Partial<BandNumbers> = {}): BandNumbers => ({
  min: band,
  max: band * 1000,
  mean: band * 100,
  stddev: band * 10,
  low: band * 2,
  high: band * 500,
  codes: null,
  ...more,
})

const answer = { tiles: '/api/images/abc/tiles/{z}/{x}/{y}?v=1&type=grey', legend: null }

interface Request {
  url: string
  signal: AbortSignal
  answer(body: unknown, status?: number): Promise<void>
  fail(): Promise<void>
}

let requests: Request[]
// false: a request does not fail when it is aborted, so its answer comes late.
let abortFails: boolean

beforeEach(() => {
  requests = []
  abortFails = true
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>(
      (url, init) =>
        new Promise<Response>((resolve, reject) => {
          const signal = init!.signal!
          if (abortFails) signal.addEventListener('abort', () => reject(signal.reason))
          requests.push({
            url: String(url),
            signal,
            answer: (body, status = 200) =>
              act(async () => resolve(Response.json(body, { status }))),
            fail: () => act(async () => reject(new TypeError('Failed to fetch'))),
          })
        }),
    ),
  )
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

const onChange = vi.fn()
const onClose = vi.fn()
beforeEach(() => {
  onChange.mockReset()
  onClose.mockReset()
})

// The panel with a layer that keeps what the panel gives it.
function Panel({ start }: { start: Layer }) {
  const [layer, setLayer] = useState(start)
  return (
    <DisplayPanel
      layer={layer}
      hidden={false}
      onChange={(settings, display) => {
        onChange(settings, display)
        setLayer((old) => ({ ...old, settings, display }))
      }}
      onClose={onClose}
    />
  )
}

function show(more: Partial<Layer> = {}, record: Partial<ImageRecord> = {}) {
  const layer: Layer = {
    image: { ...image, ...record },
    visible: true,
    placement: 'loading',
    settings: { type: 'automatic' },
    display: null,
    ...more,
  }
  const user = userEvent.setup()
  const view = render(<Panel start={layer} />)
  return { user, view }
}

const select = (name: string) => screen.getByRole('combobox', { name })
const field = (name: string) => screen.getByRole('textbox', { name })
const choose = (name: string, value: string) =>
  fireEvent.change(select(name), { target: { value } })
const type = (name: string, text: string) =>
  fireEvent.change(field(name), { target: { value: text } })
const leave = (name: string) => fireEvent.blur(field(name))
const enter = (name: string) => fireEvent.keyDown(field(name), { key: 'Enter' })

// The address of /display, as far as it differs.
const displayed = () =>
  requests.filter((r) => r.url.includes('/display?')).map((r) => r.url.split('?')[1])
const last = () => requests.at(-1)!

// Answers the requests for numbers that wait.
let answered = 0
beforeEach(() => (answered = 0))
async function giveNumbers(more: Partial<BandNumbers> = {}) {
  // Numbers that the panel has already are not asked for again.
  await act(async () => {})
  for (; answered < requests.length; answered++) {
    const request = requests[answered]
    const band = /\/bands\/(\d+)$/.exec(request.url)?.[1]
    if (band) await request.answer(numbers(Number(band), more))
  }
}

// A panel that shows the grey display of band 1, from 2 to 500.
async function grey() {
  const shown = show()
  choose('Type', 'grey')
  choose('Band', '1')
  await giveNumbers()
  await last().answer(answer)
  requests = []
  answered = 0
  onChange.mockClear()
  return shown
}

describe('the panel', () => {
  it('starts with automatic, without a request', () => {
    show()

    expect(screen.getByRole('group', { name: 'Display of river.tif' })).toHaveTextContent(
      'river.tif',
    )
    expect(select('Type')).toHaveValue('automatic')
    expect(select('Type')).toHaveFocus()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(requests).toEqual([])
  })

  it('offers no colour for one band', () => {
    show({}, { band_count: 1, band_names: [] })

    expect(screen.getByRole('option', { name: 'Colour' })).toBeDisabled()
    expect(screen.getByRole('option', { name: 'Grey' })).toBeEnabled()
  })

  it('shows the numbers of the band, and then the display on the map', async () => {
    show()

    choose('Type', 'grey')

    // The first of the automatic bands: red is band 3.
    expect(select('Band')).toHaveValue('3')
    expect(select('Range')).toHaveValue('percent')
    expect(screen.getByRole('status')).toHaveTextContent('Loading…')
    expect(requests.map((r) => r.url)).toEqual(['/api/images/abc/bands/3'])

    await giveNumbers()

    expect(field('Min')).toHaveValue('6')
    expect(field('Max')).toHaveValue('1500')
    expect(displayed()).toEqual(['type=grey&band=3&min=6&max=1500'])
    expect(onChange).not.toHaveBeenCalled()

    await last().answer(answer)

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      { type: 'grey', band: 3, range: 'percent', ranges: [[6, 1500]] },
      answer,
    )
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
  })

  it('has a band and two numbers for each colour', async () => {
    show()

    choose('Type', 'rgb')

    expect(select('Red band')).toHaveValue('3')
    expect(select('Green band')).toHaveValue('2')
    expect(select('Blue band')).toHaveValue('1')
    await giveNumbers()
    expect(field('Red minimum')).toHaveValue('6')
    expect(field('Green maximum')).toHaveValue('1000')
    expect(field('Blue minimum')).toHaveValue('2')
    expect(displayed()).toEqual([
      'type=rgb&band=3&band=2&band=1&min=6&max=1500&min=4&max=1000&min=2&max=500',
    ])
  })

  it('applies a new band and a new range at once', async () => {
    await grey()

    choose('Range', 'minmax')
    await giveNumbers()
    expect(field('Min')).toHaveValue('1')
    expect(displayed()).toEqual(['type=grey&band=1&min=1&max=1000'])

    choose('Band', '2')
    await giveNumbers()
    expect(field('Max')).toHaveValue('2000')
    expect(displayed().at(-1)).toBe('type=grey&band=2&min=2&max=2000')

    choose('Range', 'stddev')
    await giveNumbers()
    expect(displayed().at(-1)).toBe('type=grey&band=2&min=160&max=240')
  })

  it.each([
    ['is left', leave],
    ['gets Enter', enter],
  ])('sends a number when the field %s, and not while it is typed', async (_, apply) => {
    await grey()

    type('Max', '4')
    type('Max', '40')

    expect(requests).toEqual([])
    expect(select('Range')).toHaveValue('percent')

    apply('Max')

    expect(select('Range')).toHaveValue('fixed')
    await giveNumbers()
    expect(displayed()).toEqual(['type=grey&band=1&min=2&max=40'])
  })

  it('sends a number only once, and only when it changed', async () => {
    await grey()

    enter('Max')
    leave('Max')
    type('Max', '500.0')
    leave('Max')
    expect(requests).toEqual([])

    type('Max', '40')
    enter('Max')
    leave('Max')
    await giveNumbers()
    expect(displayed()).toHaveLength(1)
  })

  it.each(['', '  ', 'ten', 'Infinity'])(
    'does not send "%s", and shows the last good number again',
    async (text) => {
      await grey()

      type('Min', text)
      leave('Min')

      expect(field('Min')).toHaveValue('2')
      expect(requests).toEqual([])
      expect(select('Range')).toHaveValue('percent')
    },
  )

  it('says when the minimum is not lower than the maximum, and sends nothing', async () => {
    await grey()

    for (const text of ['500', '900']) {
      type('Min', text)
      leave('Min')
      expect(screen.getByRole('alert')).toHaveTextContent(
        'The minimum must be lower than the maximum.',
      )
    }
    expect(requests).toEqual([])
    expect(field('Min')).toHaveValue('900')

    // The other number makes the pair good.
    type('Max', '1000')
    enter('Max')

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    await giveNumbers()
    expect(displayed()).toEqual(['type=grey&band=1&min=900&max=1000'])
  })

  it('keeps the numbers of the other colours when one is typed', async () => {
    show()
    choose('Type', 'rgb')
    await giveNumbers()

    type('Green maximum', '50')
    leave('Green maximum')
    await giveNumbers()

    expect(select('Range')).toHaveValue('fixed')
    expect(displayed().at(-1)).toBe(
      'type=rgb&band=3&band=2&band=1&min=6&max=1500&min=4&max=50&min=2&max=500',
    )
    // The range that was fixed stays for a new band.
    choose('Red band', '4')
    await giveNumbers()
    expect(displayed().at(-1)).toBe(
      'type=rgb&band=4&band=2&band=1&min=6&max=1500&min=4&max=50&min=2&max=500',
    )
  })

  it('says when a band has only one value, and still shows it', async () => {
    show()

    choose('Type', 'grey')
    await giveNumbers({ min: 7, max: 7, low: 7, high: 7 })

    expect(screen.getByText('This band has only one value.')).toBeInTheDocument()
    expect(displayed()).toEqual(['type=grey&band=3&min=7&max=7'])
  })

  const failure = 'This display could not be made. Please try again.'

  it.each([
    ['no answer for the numbers', (r: Request) => r.fail(), failure],
    ['an error for the numbers', (r: Request) => r.answer({ error: 'Internal.' }, 500), failure],
    [
      'a band without values',
      (r: Request) => r.answer({ error: 'This band has no values.' }, 422),
      'This band has no values.',
    ],
  ])('keeps the display after %s', async (_, respond, text) => {
    show()
    choose('Type', 'grey')

    await respond(last())

    expect(screen.getByRole('alert')).toHaveTextContent(text)
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
    expect(displayed()).toEqual([])
    expect(onChange).not.toHaveBeenCalled()
  })

  it('keeps the display after a failure of the display, until the next change', async () => {
    await grey()
    choose('Range', 'minmax')
    await giveNumbers()

    await last().answer({ error: 'These display settings are not valid.' }, 400)

    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(onChange).not.toHaveBeenCalled()

    choose('Range', 'stddev')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('does not let a slow first answer replace a newer one', async () => {
    abortFails = false
    await grey()
    choose('Range', 'minmax')
    await giveNumbers()
    const first = last()
    choose('Range', 'stddev')
    await giveNumbers()
    const second = last()
    expect(first.signal.aborted).toBe(true)

    const newer = { ...answer, tiles: '/newer' }
    await second.answer(newer)
    await first.answer({ ...answer, tiles: '/older' })

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ range: 'stddev' }),
      newer,
    )
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
  })

  it.each([
    ['Reset', () => fireEvent.click(screen.getByRole('button', { name: 'Reset' }))],
    ['the type Automatic', () => choose('Type', 'automatic')],
  ])('gives the automatic display at once with %s, and cancels the request', async (_, act) => {
    await grey()
    choose('Range', 'minmax')
    await giveNumbers()
    const running = last()

    act()

    expect(running.signal.aborted).toBe(true)
    expect(onChange).toHaveBeenCalledExactlyOnceWith({ type: 'automatic' }, null)
    expect(select('Type')).toHaveValue('automatic')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
    expect(requests).toHaveLength(1)
  })

  it('cancels its request when it closes, and a late answer changes nothing', async () => {
    abortFails = false
    const { view } = await grey()
    choose('Range', 'minmax')
    await giveNumbers()
    const running = last()

    view.unmount()
    expect(running.signal.aborted).toBe(true)
    await running.answer(answer)

    expect(onChange).not.toHaveBeenCalled()
  })

  it('shows the settings of the display that is on the map', async () => {
    show({
      settings: { type: 'grey', band: 4, range: 'fixed', ranges: [[7, 7]] },
      display: answer,
    })

    expect(select('Type')).toHaveValue('grey')
    expect(select('Band')).toHaveValue('4')
    expect(select('Range')).toHaveValue('fixed')
    expect(field('Min')).toHaveValue('7')
    // The numbers are asked for, for the message.
    await giveNumbers({ min: 7, max: 7 })
    expect(screen.getByText('This band has only one value.')).toBeInTheDocument()
    expect(displayed()).toEqual([])
  })

  it('goes back with the button', async () => {
    const { user } = show()

    await user.click(screen.getByRole('button', { name: 'Back to the layers' }))

    expect(onClose).toHaveBeenCalledOnce()
  })
})
