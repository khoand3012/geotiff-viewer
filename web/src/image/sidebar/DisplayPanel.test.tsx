import '@testing-library/jest-dom/vitest'
import { act, cleanup, createEvent, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useEffect, useRef, useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import DisplayPanel from './DisplayPanel.tsx'
import { useLayers } from './layers.ts'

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
          // The position of the layer is not part of these tests.
          if (String(url).endsWith('/map')) return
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
const onApply = vi.fn()
const onClose = vi.fn()
beforeEach(() => {
  onChange.mockReset()
  onApply.mockReset()
  onClose.mockReset()
  // jsdom's dialog cannot open or close.
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
    this.dispatchEvent(new Event('close'))
  }
})

// The panel with the real layers, which outlive it. onChange gets what the map
// gets.
function Panel({ record, hidden }: { record: ImageRecord; hidden?: boolean }) {
  const layers = useLayers(record)
  const [open, setOpen] = useState(true)
  const layer = layers.layers[0]
  const { settings, display } = layer
  const before = useRef({ settings, display })
  useEffect(() => {
    if (before.current.settings === settings && before.current.display === display) return
    before.current = { settings, display }
    onChange(settings, display)
  }, [settings, display])

  if (!open) return <button onClick={() => setOpen(true)}>Open again</button>
  return (
    <DisplayPanel
      layer={layer}
      hidden={hidden ?? false}
      onApply={(change) => {
        onApply(change)
        layers.applyDisplay(record.id, change)
      }}
      onReset={() => layers.resetDisplay(record.id)}
      onNumbers={(band) => layers.requestNumbers(record.id, band)}
      onClose={() => {
        onClose()
        setOpen(false)
      }}
    />
  )
}

function show(record: Partial<ImageRecord> = {}) {
  const user = userEvent.setup()
  const view = render(<Panel record={{ ...image, ...record }} />)
  const hide = () => view.rerender(<Panel record={{ ...image, ...record }} hidden />)
  return { user, view, hide }
}

const back = () => fireEvent.click(screen.getByRole('button', { name: 'Back to the layers' }))
const openAgain = () => fireEvent.click(screen.getByRole('button', { name: 'Open again' }))

const select = (name: string) => screen.getByRole('combobox', { name })
const field = (name: string) => screen.getByRole('textbox', { name })
const choose = (name: string, value: string) =>
  fireEvent.change(select(name), { target: { value } })
const type = (name: string, text: string) =>
  fireEvent.change(field(name), { target: { value: text } })
const leave = (name: string) => fireEvent.blur(field(name))
const enter = (name: string) => fireEvent.keyDown(field(name), { key: 'Enter' })

const button = (name: string) => screen.getByRole('button', { name })
const press = (name: string) => fireEvent.click(button(name))
const apply = () => press('Apply')
const usable = () => button('Apply').getAttribute('aria-disabled') !== 'true'
const question = () => screen.queryByRole('dialog')
// The button of the question window.
const answerWith = (name: string) =>
  fireEvent.click(within(question()!).getByRole('button', { name }))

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
  apply()
  await giveNumbers()
  await last().answer(answer)
  requests = []
  answered = 0
  onChange.mockClear()
  onApply.mockClear()
  return shown
}

const failure = 'This display could not be made. Please try again.'

describe('the panel', () => {
  it('starts with automatic, without a request for a display', () => {
    show()

    expect(screen.getByRole('group', { name: 'Display of river.tif' })).toHaveTextContent(
      'river.tif',
    )
    expect(select('Type')).toHaveValue('automatic')
    expect(select('Type')).toHaveFocus()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    // Only the numbers of the first band, for the choice "Codes".
    expect(requests.map((r) => r.url)).toEqual(['/api/images/abc/bands/1'])
  })

  it('offers no colour for one band', () => {
    show({ band_count: 1, band_names: [] })

    expect(screen.getByRole('option', { name: 'Colour' })).toBeDisabled()
    expect(screen.getByRole('option', { name: 'Grey' })).toBeEnabled()
  })

  it('shows the numbers of the band, and the display on the map after Apply', async () => {
    show()

    choose('Type', 'grey')

    // The first of the automatic bands: red is band 3.
    expect(select('Band')).toHaveValue('3')
    expect(select('Range')).toHaveValue('percent')
    // Band 1 was asked for when the panel opened.
    expect(requests.map((r) => r.url)).toEqual([
      '/api/images/abc/bands/1',
      '/api/images/abc/bands/3',
    ])

    await giveNumbers()

    expect(field('Min')).toHaveValue('6')
    expect(field('Max')).toHaveValue('1500')
    expect(displayed()).toEqual([])
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()

    apply()
    expect(screen.getByRole('status')).toHaveTextContent('Loading…')
    await act(async () => {})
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
    apply()
    await act(async () => {})
    expect(displayed()).toEqual([
      'type=rgb&band=3&band=2&band=1&min=6&max=1500&min=4&max=1000&min=2&max=500',
    ])
  })

  it('shows the numbers of a new band and range, and applies them', async () => {
    await grey()

    choose('Range', 'minmax')
    expect(field('Min')).toHaveValue('1')
    choose('Band', '2')
    expect(requests.map((r) => r.url)).toEqual(['/api/images/abc/bands/2'])
    expect(field('Max')).toHaveValue('')
    await giveNumbers()
    expect(field('Max')).toHaveValue('2000')
    choose('Range', 'stddev')
    expect([field('Min'), field('Max')].map((f) => (f as HTMLInputElement).value)).toEqual([
      '160',
      '240',
    ])
    expect(displayed()).toEqual([])

    apply()
    await act(async () => {})
    expect(displayed()).toEqual(['type=grey&band=2&min=160&max=240'])
  })

  it.each([
    ['is left', leave],
    ['gets Enter', enter],
  ])('takes a number when the field %s, and sends it with Apply', async (_, take) => {
    await grey()

    type('Max', '4')
    type('Max', '40')

    expect(select('Range')).toHaveValue('percent')

    take('Max')

    expect(select('Range')).toHaveValue('fixed')
    expect(field('Max')).toHaveValue('40')
    expect(requests).toEqual([])
    apply()
    await act(async () => {})
    expect(displayed()).toEqual(['type=grey&band=1&min=2&max=40'])
  })

  it('can use Apply only for a number that changed', async () => {
    await grey()

    enter('Max')
    leave('Max')
    type('Max', '500.0')
    expect(usable()).toBe(false)
    leave('Max')
    expect(usable()).toBe(false)
    expect(select('Range')).toHaveValue('percent')

    type('Max', '40')
    expect(usable()).toBe(true)
    enter('Max')
    leave('Max')
    apply()
    apply()
    await act(async () => {})
    expect(displayed()).toHaveLength(1)
    expect(onApply).toHaveBeenCalledOnce()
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
      expect(usable()).toBe(false)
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
    expect(usable()).toBe(false)

    // The other number makes the pair good.
    type('Max', '1000')
    enter('Max')

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    apply()
    await act(async () => {})
    expect(displayed()).toEqual(['type=grey&band=1&min=900&max=1000'])
  })

  it('keeps the numbers of the other colours when one is typed', async () => {
    show()
    choose('Type', 'rgb')
    await giveNumbers()

    type('Green maximum', '50')
    leave('Green maximum')
    apply()
    await act(async () => {})

    expect(select('Range')).toHaveValue('fixed')
    expect(displayed().at(-1)).toBe(
      'type=rgb&band=3&band=2&band=1&min=6&max=1500&min=4&max=50&min=2&max=500',
    )
    // The range that was fixed stays for a new band.
    choose('Red band', '4')
    await giveNumbers()
    // The fields keep their numbers.
    expect(field('Red minimum')).toHaveValue('6')
    apply()
    await act(async () => {})
    expect(displayed().at(-1)).toBe(
      'type=rgb&band=4&band=2&band=1&min=6&max=1500&min=4&max=50&min=2&max=500',
    )
  })

  it('says when a band has only one value, and still shows it', async () => {
    show()

    choose('Type', 'grey')
    await giveNumbers({ min: 7, max: 7, low: 7, high: 7 })

    expect(screen.getByText('This band has only one value.')).toBeInTheDocument()
    apply()
    await act(async () => {})
    expect(displayed()).toEqual(['type=grey&band=3&min=7&max=7'])
  })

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
    apply()

    await respond(last())

    expect(screen.getByRole('alert')).toHaveTextContent(text)
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
    expect(displayed()).toEqual([])
    expect(onChange).not.toHaveBeenCalled()
  })

  it('keeps the display after a failure of the display, until the next Apply', async () => {
    await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})

    await last().answer({ error: 'These display settings are not valid.' }, 400)

    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(onChange).not.toHaveBeenCalled()

    choose('Range', 'stddev')
    apply()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('does not let a slow first answer replace a newer one', async () => {
    abortFails = false
    await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})
    const first = last()
    choose('Range', 'stddev')
    apply()
    await act(async () => {})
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
    ['Reset', () => (press('Reset'), answerWith('Reset'))],
    ['the type Automatic and Apply', () => (choose('Type', 'automatic'), apply())],
  ])('gives the automatic display with %s, and cancels the request', async (_, give) => {
    await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})
    const running = last()

    give()

    expect(running.signal.aborted).toBe(true)
    expect(onChange).toHaveBeenCalledExactlyOnceWith({ type: 'automatic' }, null)
    expect(select('Type')).toHaveValue('automatic')
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
    expect(requests).toHaveLength(1)
  })

  it('cancels its request when the viewer closes, and a late answer changes nothing', async () => {
    abortFails = false
    const { view } = await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})
    const running = last()

    view.unmount()
    expect(running.signal.aborted).toBe(true)
    await running.answer(answer)

    expect(onChange).not.toHaveBeenCalled()
  })

  it('keeps a typed number after a failure, and Apply sends it again', async () => {
    await grey()
    type('Max', '40')
    apply()
    await act(async () => {})
    await last().answer({ error: 'Internal.' }, 500)
    requests = []

    expect(field('Max')).toHaveValue('40')
    leave('Max')
    enter('Max')
    expect(requests).toEqual([])

    apply()
    await act(async () => {})
    expect(displayed()).toEqual(['type=grey&band=1&min=2&max=40'])
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it.each([
    ['Type', 'rgb'],
    ['Band', '2'],
    ['Range', 'minmax'],
  ])('keeps the choice of %s after a failed change', async (name, next) => {
    await grey()
    choose(name, next)
    await giveNumbers()
    apply()
    await act(async () => {})

    await last().answer({ error: 'Internal.' }, 500)

    expect(select(name)).toHaveValue(next)
    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(usable()).toBe(true)
  })

  it('has one status element that stays, for both texts', async () => {
    show()
    const status = screen.getByRole('status')
    expect(status).toBeEmptyDOMElement()

    choose('Type', 'grey')
    apply()
    expect(status).toHaveTextContent('Loading…')
    await giveNumbers({ min: 7, max: 7, low: 7, high: 7 })
    await last().answer(answer)

    expect(screen.getByRole('status')).toBe(status)
    expect(status).toHaveTextContent('This band has only one value.')
    expect(status).not.toHaveTextContent('Loading…')
  })

  it('shows the settings of the display that is on the map when it is opened again', async () => {
    show()
    choose('Type', 'grey')
    choose('Band', '4')
    apply()
    await giveNumbers({ min: 7, max: 7, low: 7, high: 7 })
    await last().answer(answer)
    requests = []

    back()
    openAgain()

    expect(select('Type')).toHaveValue('grey')
    expect(select('Band')).toHaveValue('4')
    expect(field('Min')).toHaveValue('7')
    expect(screen.getByRole('status')).toHaveTextContent('This band has only one value.')
    expect(requests).toEqual([])
  })

  it.each(['1', 'ten'])('drops "%s" when it goes back with "Discard"', async (text) => {
    await grey()
    type('Max', text)

    fireEvent.keyDown(field('Max'), { key: 'Escape' })
    answerWith('Discard')
    openAgain()

    expect(field('Max')).toHaveValue('500')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(requests).toEqual([])
  })

  it('shows the settings of a running request when it is opened again', async () => {
    abortFails = false
    await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})
    const older = last()

    back()
    expect(question()).not.toBeInTheDocument()
    openAgain()

    expect(select('Range')).toHaveValue('minmax')
    expect(field('Max')).toHaveValue('1000')
    expect(screen.getByRole('status')).toHaveTextContent('Loading…')

    choose('Range', 'stddev')
    apply()
    await act(async () => {})
    await last().answer({ ...answer, tiles: '/newer' })
    await older.answer({ ...answer, tiles: '/older' })

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ range: 'stddev' }),
      { ...answer, tiles: '/newer' },
    )
  })

  it('keeps the message of a failure while it was closed', async () => {
    await grey()
    type('Max', '40')
    apply()
    await act(async () => {})
    back()

    await last().answer({ error: 'Internal.' }, 500)
    openAgain()

    // The display that is on the map.
    expect(select('Range')).toHaveValue('percent')
    expect(field('Max')).toHaveValue('500')
    expect(screen.getByRole('alert')).toHaveTextContent(failure)

    press('Reset')
    answerWith('Reset')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  // The numbers of the first band are not there yet.
  it('lets a slow old answer for the numbers change nothing', async () => {
    abortFails = false
    show()
    choose('Type', 'grey')
    apply()
    const old = last()
    choose('Band', '2')
    apply()
    await last().answer(numbers(2))
    await last().answer(answer)
    requests = []

    await old.answer(numbers(3, { min: 9, max: 9, low: 9, high: 9 }))

    expect(select('Band')).toHaveValue('2')
    expect(field('Max')).toHaveValue('1000')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
    expect(requests).toEqual([])
    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ band: 2 }),
      answer,
    )
  })

  it('goes back with the button', async () => {
    const { user } = show()

    await user.click(screen.getByRole('button', { name: 'Back to the layers' }))

    expect(onClose).toHaveBeenCalledOnce()
  })
})

// A panel that shows band 1 with a ramp, from 2 to 500.
async function ramp(more: Partial<BandNumbers> = {}) {
  const shown = show()
  choose('Type', 'ramp')
  choose('Band', '1')
  apply()
  await giveNumbers(more)
  await last().answer(answer)
  requests = []
  answered = 0
  onChange.mockClear()
  return shown
}

// Applies the choices, and gives the address of the request.
const lastDisplay = async () => {
  apply()
  await giveNumbers()
  return displayed().at(-1)
}

describe('the panel with a colour ramp', () => {
  it('starts with viridis, smooth', async () => {
    show()

    choose('Type', 'ramp')
    apply()
    await giveNumbers()

    expect(select('Ramp')).toHaveValue('viridis')
    expect(screen.getByRole('checkbox', { name: 'Reverse' })).not.toBeChecked()
    expect(select('Steps')).toHaveValue('0')
    expect(screen.queryByRole('combobox', { name: 'Method' })).not.toBeInTheDocument()
    expect(screen.queryByRole('textbox', { name: 'Middle value' })).not.toBeInTheDocument()
    expect(displayed()).toEqual(['type=ramp&band=3&min=6&max=1500&ramp=viridis'])

    await last().answer(answer)

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ type: 'ramp', band: 3 }),
      answer,
    )
  })

  it('offers the six ramps, and shows the colours of the chosen one', async () => {
    await ramp()

    const names = [...select('Ramp').querySelectorAll('option')].map((option) => option.value)
    expect(names).toEqual(['grey', 'viridis', 'magma', 'cividis', 'RdBu', 'BrBG'])
    const strip = screen.getByTestId('ramp-strip')
    // jsdom writes the colours as rgb().
    expect(strip.style.backgroundImage).toMatch(/rgb\(68, 1, 84\).*rgb\(253, 231, 37\)/)

    fireEvent.click(screen.getByRole('checkbox', { name: 'Reverse' }))

    expect(screen.getByTestId('ramp-strip').style.backgroundImage).toMatch(
      /rgb\(253, 231, 37\).*rgb\(68, 1, 84\)/,
    )
    expect(await lastDisplay()).toBe('type=ramp&band=1&min=2&max=500&ramp=viridis&reverse=1')
  })

  it('has classes with equal intervals or quantiles', async () => {
    await ramp()

    choose('Steps', '5')

    expect(select('Method')).toHaveValue('equal')
    const steps = [...select('Steps').querySelectorAll('option')].map((option) => option.value)
    expect(steps).toEqual(['0', '3', '4', '5', '6', '7', '8', '9'])
    expect(await lastDisplay()).toBe(
      'type=ramp&band=1&min=2&max=500&ramp=viridis&classes=5&mode=equal',
    )

    choose('Method', 'quantile')
    expect(await lastDisplay()).toBe(
      'type=ramp&band=1&min=2&max=500&ramp=viridis&classes=5&mode=quantile',
    )

    choose('Steps', '0')
    expect(await lastDisplay()).toBe('type=ramp&band=1&min=2&max=500&ramp=viridis')
  })

  it.each(['RdBu', 'BrBG'])('has a middle value for %s, with the same distance on both sides', async (name) => {
    await ramp({ low: -40, high: 90, min: -50, max: 100 })

    choose('Ramp', name)

    expect(await lastDisplay()).toBe(`type=ramp&band=1&min=-90&max=90&ramp=${name}`)
    expect(field('Min')).toHaveValue('-90')
    expect(field('Max')).toHaveValue('90')
    expect(field('Middle value')).toHaveValue('0')

    type('Middle value', '10')
    expect(displayed()).toHaveLength(1)
    enter('Middle value')

    expect(await lastDisplay()).toBe(`type=ramp&band=1&min=-70&max=90&ramp=${name}`)
    expect(select('Range')).toHaveValue('percent')

    // A sequential ramp has the range of the band again.
    choose('Ramp', 'magma')
    expect(await lastDisplay()).toBe('type=ramp&band=1&min=-40&max=90&ramp=magma')
  })

  it('takes the typed numbers of a fixed range as they are', async () => {
    await ramp({ low: -40, high: 90 })
    choose('Ramp', 'RdBu')
    await giveNumbers()

    type('Min', '-20')
    leave('Min')

    expect(await lastDisplay()).toBe('type=ramp&band=1&min=-20&max=90&ramp=RdBu')
    expect(field('Middle value')).toBeDisabled()
  })

  it.each(['', 'ten'])('does not send "%s" as the middle value', async (text) => {
    await ramp()
    choose('Ramp', 'RdBu')
    await giveNumbers()
    requests = []

    type('Middle value', text)
    leave('Middle value')

    expect(field('Middle value')).toHaveValue('0')
    expect(requests).toEqual([])
  })

  it('keeps the band and the range between grey and ramp', async () => {
    await grey()
    type('Max', '40')
    enter('Max')
    expect(await lastDisplay()).toBe('type=grey&band=1&min=2&max=40')

    choose('Type', 'ramp')

    expect(await lastDisplay()).toBe('type=ramp&band=1&min=2&max=40&ramp=viridis')
    expect(select('Range')).toHaveValue('fixed')

    choose('Type', 'grey')
    expect(await lastDisplay()).toBe('type=grey&band=1&min=2&max=40')

    choose('Range', 'minmax')
    choose('Type', 'ramp')
    expect(await lastDisplay()).toBe('type=ramp&band=1&min=1&max=1000&ramp=viridis')
  })

  it('keeps the ramp and the steps for another band', async () => {
    await ramp()
    choose('Ramp', 'magma')
    choose('Steps', '3')
    await lastDisplay()

    choose('Band', '2')

    expect(await lastDisplay()).toBe(
      'type=ramp&band=2&min=4&max=1000&ramp=magma&classes=3&mode=equal',
    )
  })

  it('says when a band has only one value, also with a diverging ramp', async () => {
    await ramp({ min: 7, max: 7, low: 7, high: 7 })

    choose('Ramp', 'RdBu')

    expect(screen.getByText('This band has only one value.')).toBeInTheDocument()
    expect(await lastDisplay()).toBe('type=ramp&band=1&min=7&max=7&ramp=RdBu')
  })

  it('shows the middle of a fixed range, which it cannot change', async () => {
    await ramp({ low: -40, high: 90 })
    choose('Ramp', 'RdBu')
    await giveNumbers()

    type('Min', '-20')
    leave('Min')

    expect(field('Middle value')).toHaveValue('35')
    await lastDisplay()
    await last().answer(answer)
    expect(field('Middle value')).toHaveValue('35')
  })
})

const codesOption = () => screen.getByRole('option', { name: /^Codes/ })
const colour = (code: number) => screen.getByLabelText<HTMLInputElement>(`Code ${code}`)
// As the picker of the browser: "input" for each move, then "change".
const move = (code: number, value: string) =>
  fireEvent.input(colour(code), { target: { value } })
const pick = (code: number, value: string) =>
  fireEvent.change(colour(code), { target: { value } })
// The colours of the last request for a display.
async function sent() {
  apply()
  await act(async () => {})
  return new URLSearchParams(displayed().at(-1)).getAll('color')
}

// Answers the request for the display, which starts after the numbers.
async function draw() {
  await act(async () => {})
  await last().answer(answer)
}

// A panel that shows band 1 with the codes 1 and 5.
async function codes() {
  const shown = show()
  await giveNumbers({ codes: [1, 5] })
  choose('Type', 'codes')
  apply()
  await draw()
  requests = []
  answered = 0
  onChange.mockClear()
  onApply.mockClear()
  return shown
}

describe('the panel with codes', () => {
  it('asks for the numbers in the background, and then offers codes', async () => {
    show()

    expect(codesOption()).toBeDisabled()
    expect(codesOption()).toHaveTextContent(/^Codes$/)
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
    expect(select('Type')).toBeEnabled()

    await giveNumbers({ codes: [1, 5] })

    expect(codesOption()).toBeEnabled()
    expect(displayed()).toEqual([])
    expect(onChange).not.toHaveBeenCalled()
  })

  it('says why codes cannot be chosen', async () => {
    show()

    await giveNumbers({ codes: null })

    expect(codesOption()).toBeDisabled()
    expect(codesOption()).toHaveTextContent('More than 256 different values')
  })

  it('shows no message when the numbers cannot be loaded', async () => {
    show()

    await last().answer({ error: 'Internal.' }, 500)

    expect(codesOption()).toBeDisabled()
    expect(codesOption()).toHaveTextContent(/^Codes$/)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('does not ask again for numbers that it has, when it opens again', async () => {
    await grey()
    choose('Band', '2')
    apply()
    await giveNumbers()
    await draw()
    back()
    requests = []

    openAgain()

    // They are there already.
    expect(requests).toEqual([])
  })

  it('asks once for the numbers of a band that a change needs too', async () => {
    show()
    const background = last()

    choose('Type', 'grey')
    choose('Band', '1')
    apply()

    expect(requests.filter((r) => r.url.endsWith('/bands/1'))).toEqual([background])
    expect(background.signal.aborted).toBe(false)
    await giveNumbers({ codes: [1, 5] })
    await draw()
    expect(codesOption()).toBeEnabled()
    expect(requests.filter((r) => r.url.endsWith('/bands/1'))).toHaveLength(1)
  })

  it('does not lose a change while the numbers are asked for', async () => {
    show()

    choose('Type', 'grey')
    apply()
    await giveNumbers()
    await draw()

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ type: 'grey', band: 3 }),
      answer,
    )
  })

  it('shows each code with its start colour', async () => {
    show()
    await giveNumbers({ codes: [-2, 1, 5] })

    choose('Type', 'codes')

    expect(select('Band')).toHaveValue('1')
    expect(colour(-2)).toHaveAttribute('type', 'color')
    expect([colour(-2).value, colour(1).value, colour(5).value]).toEqual([
      '#1b9e77',
      '#d95f02',
      '#7570b3',
    ])
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    expect(screen.queryByRole('combobox', { name: 'Range' })).not.toBeInTheDocument()
    apply()
    await giveNumbers()
    expect(displayed()).toEqual([
      'type=codes&band=1&color=-2%3A1b9e77&color=1%3Ad95f02&color=5%3A7570b3',
    ])
  })

  it('takes each colour of the picker, and sends the last one with Apply', async () => {
    await codes()

    move(5, '#000001')
    move(5, '#000002')
    pick(5, '#123456')

    expect(colour(5).value).toBe('#123456')
    await act(async () => {})
    expect(requests).toEqual([])
    expect(await sent()).toEqual(['1:1b9e77', '5:123456'])
  })

  it('keeps the chosen colours of a band until Reset', async () => {
    await codes()
    pick(5, '#123456')
    apply()
    await draw()

    // Another type and back, also when the panel was closed.
    choose('Type', 'grey')
    apply()
    await draw()
    expect(screen.queryByLabelText('Code 5')).not.toBeInTheDocument()
    expect(field('Min')).toHaveValue('2')
    back()
    openAgain()
    choose('Type', 'codes')

    expect(colour(5).value).toBe('#123456')
    expect(await sent()).toEqual(['1:1b9e77', '5:123456'])
    await draw()

    choose('Type', 'automatic')
    apply()
    choose('Type', 'codes')
    expect(colour(5).value).toBe('#123456')

    // Automatic is on the map, so there is no question.
    press('Reset')
    choose('Type', 'codes')
    expect(colour(5).value).toBe('#d95f02')
  })

  it('keeps a colour that was chosen just before another type', async () => {
    await codes()
    pick(5, '#123456')

    choose('Type', 'grey')
    apply()
    await draw()
    choose('Type', 'codes')

    expect(colour(5).value).toBe('#123456')
  })

  it('has its own colours for each band', async () => {
    await codes()
    pick(5, '#123456')
    apply()
    await draw()

    choose('Band', '2')
    await giveNumbers({ codes: [1, 5] })

    expect(colour(5).value).toBe('#d95f02')
    expect(await sent()).toEqual(['1:1b9e77', '5:d95f02'])
    expect(displayed().at(-1)).toMatch(/^type=codes&band=2&/)
  })

  it('keeps the display, and says why, for a band without codes', async () => {
    await codes()

    choose('Band', '2')
    await giveNumbers({ codes: null })
    apply()
    await act(async () => {})

    expect(screen.getByRole('alert')).toHaveTextContent('More than 256 different values')
    expect(select('Type')).toHaveValue('codes')
    expect(select('Band')).toHaveValue('2')
    expect(screen.queryByText('Loading…')).not.toBeInTheDocument()
    expect(displayed()).toEqual([])
    expect(onChange).not.toHaveBeenCalled()
  })

  it('keeps the chosen colour after a failure, and Apply sends it again', async () => {
    await codes()
    pick(5, '#123456')
    apply()
    await act(async () => {})

    await last().answer({ error: 'Internal.' }, 500)

    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(colour(5).value).toBe('#123456')
    expect(await sent()).toEqual(['1:1b9e77', '5:123456'])
    expect(displayed()).toHaveLength(2)
  })

  it('has a list of 256 codes that scrolls', async () => {
    show()
    await giveNumbers({ codes: Array.from({ length: 256 }, (_, i) => i) })

    choose('Type', 'codes')

    expect(screen.getAllByLabelText(/^Code \d+$/)).toHaveLength(256)
    expect(screen.getByRole('list')).toHaveClass('max-h-64', 'overflow-y-auto')
    // So that the hidden texts of the codes do not make the page scroll.
    expect(screen.getByRole('list')).toHaveClass('relative')
  })
})

const slider = (name: string) => screen.getByRole<HTMLInputElement>('slider', { name })
// As the slider of the browser: "input" for each step and each key.
const slide = (name: string, value: string) =>
  fireEvent.input(slider(name), { target: { value } })
const hill = (azimuth: number, altitude: number, z: number, band = 1) =>
  `type=hillshade&band=${band}&azimuth=${azimuth}&altitude=${altitude}&z=${z}`

// A panel that shows band 1 as a hillshade with its first light.
async function hillshade() {
  const shown = show()
  choose('Type', 'hillshade')
  apply()
  await draw()
  requests = []
  answered = 0
  onChange.mockClear()
  return shown
}

const wrongExaggeration = 'The exaggeration must be from 0.1 to 100.'

describe('the panel with a hillshade', () => {
  it('has two sliders and a number, and draws without the numbers of the band', async () => {
    show()

    choose('Type', 'hillshade')

    expect(select('Band')).toHaveValue('1')
    expect(slider('Direction')).toHaveValue('315')
    expect(slider('Direction')).toHaveAttribute('min', '0')
    expect(slider('Direction')).toHaveAttribute('max', '360')
    expect(slider('Direction')).toHaveAttribute('step', '1')
    expect(slider('Height')).toHaveValue('45')
    expect(slider('Height')).toHaveAttribute('min', '0')
    expect(slider('Height')).toHaveAttribute('max', '90')
    expect(slider('Height')).toHaveAttribute('step', '1')
    expect(screen.getByTestId('Direction value')).toHaveTextContent('315')
    expect(screen.getByTestId('Height value')).toHaveTextContent('45')
    expect(field('Exaggeration')).toHaveValue('1')
    expect(screen.queryByRole('combobox', { name: 'Range' })).not.toBeInTheDocument()
    apply()
    await act(async () => {})
    expect(displayed()).toEqual([hill(315, 45, 1)])
    // Only the one of the background, for the choice "Codes".
    expect(requests.filter((r) => r.url.includes('/bands/'))).toHaveLength(1)

    await last().answer(answer)

    expect(onChange).toHaveBeenCalledExactlyOnceWith(
      { type: 'hillshade', band: 1, light: { azimuth: 315, altitude: 45, z: 1 } },
      answer,
    )
  })

  it.each([
    ['Direction', '90', hill(90, 45, 1)],
    ['Height', '30', hill(315, 30, 1)],
  ])('shows %s while it moves, and sends it with Apply', async (name, value, query) => {
    await hillshade()

    slide(name, '12')
    expect(screen.getByTestId(`${name} value`)).toHaveTextContent('12')
    slide(name, value)
    expect(screen.getByTestId(`${name} value`)).toHaveTextContent(value)
    expect(slider(name)).toHaveValue(value)
    await act(async () => {})
    expect(requests).toEqual([])

    apply()

    await act(async () => {})
    expect(displayed()).toEqual([query])
    expect(slider(name)).toHaveValue(value)
    expect(screen.getByTestId(`${name} value`)).toHaveTextContent(value)
  })

  // Each key of the keyboard moves it by one step.
  it('keeps the focus on a slider, so that the next key moves it again', async () => {
    await hillshade()
    slider('Direction').focus()

    slide('Direction', '316')
    expect(slider('Direction')).toHaveFocus()
    slide('Direction', '317')

    expect(slider('Direction')).toHaveFocus()
    expect(slider('Direction')).toHaveValue('317')
  })

  it.each([
    ['is left', leave],
    ['gets Enter', enter],
  ])('takes the exaggeration when the field %s', async (_, take) => {
    await hillshade()

    type('Exaggeration', '2.5')
    take('Exaggeration')
    await act(async () => {})
    expect(requests).toEqual([])
    apply()

    await act(async () => {})
    expect(displayed()).toEqual([hill(315, 45, 2.5)])
  })

  it.each(['0.1', '100'])('takes %s as the exaggeration', async (text) => {
    await hillshade()

    type('Exaggeration', text)
    enter('Exaggeration')
    apply()

    await act(async () => {})
    expect(displayed()).toEqual([hill(315, 45, Number(text))])
  })

  it.each(['0.09', '100.5', '0', '-2'])(
    'says that %s is no exaggeration, and sends nothing',
    async (text) => {
      await hillshade()

      type('Exaggeration', text)
      leave('Exaggeration')

      expect(screen.getByRole('alert')).toHaveTextContent(wrongExaggeration)
      expect(field('Exaggeration')).toHaveValue(text)
      expect(field('Exaggeration')).not.toHaveAttribute('readonly')
      await act(async () => {})
      expect(requests).toEqual([])

      expect(usable()).toBe(false)

      type('Exaggeration', '3')
      enter('Exaggeration')
      expect(screen.queryByRole('alert')).not.toBeInTheDocument()
      apply()
      await act(async () => {})
      expect(displayed()).toEqual([hill(315, 45, 3)])
    },
  )

  it.each(['', 'ten'])('does not send "%s" as the exaggeration', async (text) => {
    await hillshade()

    type('Exaggeration', text)
    leave('Exaggeration')

    expect(field('Exaggeration')).toHaveValue('1')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(requests).toEqual([])
  })

  it('keeps the whole light after a failure, and Apply sends it again', async () => {
    await hillshade()
    slide('Direction', '90')
    slide('Height', '30')
    type('Exaggeration', '4')
    apply()
    await act(async () => {})

    await last().answer({ error: 'Internal.' }, 500)

    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(slider('Direction')).toHaveValue('90')
    expect(screen.getByTestId('Direction value')).toHaveTextContent('90')
    expect(slider('Height')).toHaveValue('30')
    expect(field('Exaggeration')).toHaveValue('4')
    apply()
    await act(async () => {})
    expect(displayed()).toEqual([hill(90, 30, 4), hill(90, 30, 4)])
  })

  it('keeps the light for another type, until Reset', async () => {
    await hillshade()
    slide('Direction', '90')
    apply()
    await draw()
    type('Exaggeration', '2')
    apply()
    await draw()

    for (const other of ['grey', 'automatic']) {
      choose('Type', other)
      await giveNumbers()
      choose('Type', 'hillshade')
      expect(slider('Direction')).toHaveValue('90')
      expect(field('Exaggeration')).toHaveValue('2')
      apply()
      await act(async () => {})
      expect(displayed().at(-1)).toBe(hill(90, 45, 2))
    }

    press('Reset')
    answerWith('Reset')
    choose('Type', 'hillshade')
    expect(slider('Direction')).toHaveValue('315')
    expect(field('Exaggeration')).toHaveValue('1')
  })

  it('keeps the band between hillshade and the other types with one band', async () => {
    await hillshade()
    choose('Band', '2')
    apply()
    await act(async () => {})
    expect(displayed().at(-1)).toBe(hill(315, 45, 1, 2))

    choose('Type', 'grey')
    expect(select('Band')).toHaveValue('2')
    expect(await lastDisplay()).toBe('type=grey&band=2&min=4&max=1000')

    choose('Type', 'hillshade')
    expect(select('Band')).toHaveValue('2')
    apply()
    await act(async () => {})
    expect(displayed().at(-1)).toBe(hill(315, 45, 1, 2))
  })
})

const discard = 'Discard the changes that are not applied?'
const resetQuestion = 'Reset the display of this layer?'

describe('the panel and Apply', () => {
  it('has the settings in "Band rendering", and Apply above Reset', () => {
    show()

    const section = screen.getByRole('region', { name: 'Band rendering' })
    expect(section).toContainElement(select('Type'))
    expect(section).not.toContainElement(button('Apply'))
    expect(button('Apply').compareDocumentPosition(button('Reset'))).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    )
    expect(button('Apply').parentElement).toHaveClass('sticky', 'bottom-0', 'bg-surface')
  })

  it('sends all changes as one request, and nothing before', async () => {
    await grey()

    choose('Type', 'ramp')
    choose('Range', 'minmax')
    choose('Band', '2')
    await giveNumbers()
    type('Max', '40')
    leave('Max')
    await act(async () => {})

    expect(displayed()).toEqual([])
    expect(onApply).not.toHaveBeenCalled()
    expect(onChange).not.toHaveBeenCalled()

    apply()
    await act(async () => {})

    expect(onApply).toHaveBeenCalledOnce()
    expect(displayed()).toEqual(['type=ramp&band=2&min=2&max=40&ramp=viridis'])
  })

  it('sends a number that was just typed, with one click', async () => {
    const { user } = await grey()
    await user.clear(field('Max'))
    await user.type(field('Max'), '40')

    await user.click(button('Apply'))
    await act(async () => {})

    expect(onApply).toHaveBeenCalledOnce()
    expect(displayed()).toEqual(['type=grey&band=1&min=2&max=40'])
    expect(field('Max')).toHaveValue('40')
  })

  it('keeps the focus on an Apply that cannot be used', async () => {
    const { user } = await grey()
    expect(usable()).toBe(false)
    await user.click(button('Apply'))
    expect(onApply).not.toHaveBeenCalled()

    choose('Range', 'minmax')
    expect(usable()).toBe(true)
    await user.click(button('Apply'))

    expect(usable()).toBe(false)
    expect(button('Apply')).not.toBeDisabled()
    expect(button('Apply')).toHaveFocus()
    await user.click(button('Apply'))
    expect(onApply).toHaveBeenCalledOnce()
  })

  it.each([
    ['a minimum that is not lower than the maximum', 'Min', '900', 'grey'],
    ['an exaggeration of 0.09', 'Exaggeration', '0.09', 'hillshade'],
  ])('cannot use Apply with %s', async (_, name, text, kind) => {
    await grey()
    choose('Type', kind)
    expect(usable()).toBe(kind !== 'grey')

    // Before the field is left.
    type(name, text)
    expect(usable()).toBe(false)
    apply()
    expect(onApply).not.toHaveBeenCalled()
  })

  it.each([
    ['Range', 'minmax', 'percent'],
    ['Band', '2', '1'],
    ['Type', 'automatic', 'grey'],
  ])('cannot use Apply when %s is set back to the value of the map', async (name, next, old) => {
    await grey()
    if (name === 'Type') {
      // Automatic is on the map.
      press('Reset')
      answerWith('Reset')
      choose('Type', 'grey')
      expect(usable()).toBe(true)
      choose('Type', 'automatic')
    } else {
      choose(name, next)
      expect(usable()).toBe(true)
      choose(name, old)
    }

    expect(usable()).toBe(false)
  })

  it('cannot use Apply when a code colour is set back to its start', async () => {
    await codes()

    pick(5, '#123456')
    expect(usable()).toBe(true)
    pick(5, '#d95f02')

    expect(usable()).toBe(false)
  })

  it('waits with Apply for the numbers of a band', async () => {
    await grey()
    choose('Band', '2')

    apply()

    expect(screen.getByRole('status')).toHaveTextContent('Loading…')
    expect(displayed()).toEqual([])
    await giveNumbers()
    expect(displayed()).toEqual(['type=grey&band=2&min=4&max=1000'])
  })

  it('has empty fields without numbers, and Apply then says that it failed', async () => {
    await grey()
    choose('Band', '2')

    await last().answer({ error: 'Internal.' }, 500)

    expect(field('Min')).toHaveValue('')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    apply()
    await last().answer({ error: 'Internal.' }, 500)
    expect(screen.getByRole('alert')).toHaveTextContent(failure)
  })

  it('takes a number with Enter, and sends nothing', async () => {
    const { user } = await grey()
    await user.clear(field('Max'))
    await user.type(field('Max'), '40{Enter}')

    expect(select('Range')).toHaveValue('fixed')
    expect(onApply).not.toHaveBeenCalled()
    expect(requests).toEqual([])
  })

  it('keeps a number of one colour that was typed before the others are there', async () => {
    show()
    choose('Type', 'rgb')
    await last().answer(numbers(2))
    await act(async () => {})
    // Only the numbers of band 1 and of the last one, band 2, are there.
    await requests[0].answer(numbers(1))

    type('Green maximum', '50')
    leave('Green maximum')
    apply()
    await giveNumbers()

    expect(displayed()).toEqual([
      'type=rgb&band=3&band=2&band=1&min=6&max=1500&min=4&max=50&min=2&max=500',
    ])
  })

  it('keeps a code colour and a slider of the light for another type', async () => {
    await codes()
    pick(5, '#123456')
    choose('Type', 'hillshade')
    slide('Direction', '90')
    choose('Type', 'grey')

    choose('Type', 'codes')
    expect(colour(5).value).toBe('#123456')
    choose('Type', 'hillshade')
    expect(slider('Direction')).toHaveValue('90')
    await act(async () => {})
    expect(onApply).not.toHaveBeenCalled()
    expect(displayed()).toEqual([])
  })
})

describe('the panel while a change is loading', () => {
  async function loading() {
    await grey()
    choose('Range', 'minmax')
    apply()
    await act(async () => {})
    return last()
  }

  it.each([
    ['arrives', (r: Request) => r.answer(answer)],
    ['fails', (r: Request) => r.answer({ error: 'Internal.' }, 500)],
  ])('keeps a control that was changed when the change %s', async (_, end) => {
    const running = await loading()
    expect(usable()).toBe(false)
    choose('Range', 'stddev')
    expect(usable()).toBe(true)

    await end(running)

    expect(select('Range')).toHaveValue('stddev')
    expect(usable()).toBe(true)
  })

  it('shows the message of a failure, and can apply the same again', async () => {
    const running = await loading()

    await running.answer({ error: 'Internal.' }, 500)

    expect(screen.getByRole('alert')).toHaveTextContent(failure)
    expect(select('Range')).toHaveValue('minmax')
    expect(field('Max')).toHaveValue('1000')
    apply()
    await act(async () => {})
    expect(displayed()).toEqual([
      'type=grey&band=1&min=1&max=1000',
      'type=grey&band=1&min=1&max=1000',
    ])
  })
})

describe('the question of Reset', () => {
  it('does not come for a layer at the start values', () => {
    show()

    press('Reset')

    expect(question()).not.toBeInTheDocument()
  })

  it('does not come for choices that were never applied, which go back', async () => {
    show()
    await giveNumbers()
    choose('Type', 'grey')
    await giveNumbers()
    type('Max', '40')

    press('Reset')

    expect(question()).not.toBeInTheDocument()
    expect(select('Type')).toHaveValue('automatic')
    expect(usable()).toBe(false)
    choose('Type', 'grey')
    expect(field('Max')).toHaveValue('1500')
  })

  it.each(['with a display on the map', 'while a change is loading'])(
    'comes %s, and "Cancel" changes nothing',
    async (when) => {
      if (when === 'with a display on the map') await grey()
      else {
        show()
        choose('Type', 'grey')
        apply()
      }
      choose('Range', 'stddev')

      press('Reset')

      expect(screen.getByRole('dialog', { name: resetQuestion })).toBeInTheDocument()
      expect(within(question()!).getByRole('button', { name: 'Cancel' })).toHaveFocus()
      answerWith('Cancel')
      expect(question()).not.toBeInTheDocument()
      expect(select('Range')).toHaveValue('stddev')
      expect(onChange).not.toHaveBeenCalled()
    },
  )

  it('gives Automatic with "Reset", without a click on Apply', async () => {
    await grey()

    press('Reset')
    answerWith('Reset')

    expect(question()).not.toBeInTheDocument()
    expect(select('Type')).toHaveValue('automatic')
    expect(onChange).toHaveBeenCalledExactlyOnceWith({ type: 'automatic' }, null)
    expect(onApply).not.toHaveBeenCalled()
  })

  it('comes with a number that was just typed, which "Reset" drops', async () => {
    const { user } = await grey()
    await user.clear(field('Max'))
    await user.type(field('Max'), '40')

    await user.click(button('Reset'))
    await user.click(within(question()!).getByRole('button', { name: 'Reset' }))

    expect(select('Type')).toHaveValue('automatic')
    expect(onApply).not.toHaveBeenCalled()
  })
})

describe('the question of going back', () => {
  const escape = (target: Element) => {
    const event = createEvent.keyDown(target, { key: 'Escape' })
    fireEvent(target, event)
    return event
  }
  const ways: [string, () => void][] = [
    ['"←"', back],
    ['Escape', () => void escape(document.body)],
  ]

  it.each(ways)('does not come for %s without a change', async (_, goBack) => {
    await grey()

    goBack()

    expect(question()).not.toBeInTheDocument()
    expect(onClose).toHaveBeenCalledOnce()
  })

  it.each(ways)('comes for %s with a change, and "Cancel" keeps it', async (_, goBack) => {
    await grey()
    choose('Range', 'minmax')

    goBack()

    expect(screen.getByRole('dialog', { name: discard })).toBeInTheDocument()
    answerWith('Cancel')
    expect(question()).not.toBeInTheDocument()
    expect(select('Range')).toHaveValue('minmax')
    expect(onClose).not.toHaveBeenCalled()
  })

  it.each(['40', '1', 'ten'])('comes for Escape in a field with "%s", which stays', async (text) => {
    await grey()
    field('Max').focus()
    type('Max', text)

    const event = escape(field('Max'))

    // So that the viewer stays open.
    expect(event.defaultPrevented).toBe(true)
    expect(screen.getByRole('dialog', { name: discard })).toBeInTheDocument()
    answerWith('Cancel')
    expect(field('Max')).toHaveValue(text)
    expect(onClose).not.toHaveBeenCalled()
  })

  it('closes with "Discard", and sends nothing', async () => {
    await grey()
    choose('Range', 'minmax')
    back()

    answerWith('Discard')

    expect(onClose).toHaveBeenCalledOnce()
    expect(onApply).not.toHaveBeenCalled()
    expect(requests).toEqual([])
  })

  it('comes for "←" after a number was typed', async () => {
    const { user } = await grey()
    await user.clear(field('Max'))
    await user.type(field('Max'), '40')

    await user.click(button('Back to the layers'))

    expect(screen.getByRole('dialog', { name: discard })).toBeInTheDocument()
  })

  it('opens and cancels the question with each Escape, one at a time', async () => {
    await grey()
    field('Max').focus()
    type('Max', '1')

    for (const open of [true, false, true, false]) {
      // So that the browser closes no dialog by itself.
      expect(escape(document.body).defaultPrevented).toBe(true)
      expect(screen.queryAllByRole('dialog')).toHaveLength(open ? 1 : 0)
    }

    expect(field('Max')).toHaveValue('1')
    expect(onClose).not.toHaveBeenCalled()
  })

  it('does not come from a hidden panel, and goes when the panel is hidden', async () => {
    const { hide } = await grey()
    choose('Range', 'minmax')
    escape(document.body)

    hide()

    expect(question()).not.toBeInTheDocument()
    expect(escape(document.body).defaultPrevented).toBe(false)
    expect(question()).not.toBeInTheDocument()
  })
})

describe('the panel with choices that the type hides', () => {
  // Grey on the map, on a band that has codes.
  async function greyWithCodes() {
    const shown = show()
    await giveNumbers({ codes: [1, 5] })
    choose('Type', 'grey')
    choose('Band', '1')
    apply()
    await draw()
    requests = []
    onApply.mockClear()
    return shown
  }

  it('asks before "←" drops a code colour, and Apply saves it', async () => {
    await greyWithCodes()
    choose('Type', 'codes')
    pick(5, '#123456')
    choose('Type', 'grey')

    back()
    expect(screen.getByRole('dialog', { name: discard })).toBeInTheDocument()
    answerWith('Cancel')
    expect(usable()).toBe(true)
    apply()

    expect(onApply).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({ codeColours: { 1: { 5: '#123456' } } }),
    )
    // The display of the map stays.
    await act(async () => {})
    expect(requests).toEqual([])
    expect(usable()).toBe(false)
    back()
    expect(question()).not.toBeInTheDocument()
    openAgain()
    choose('Type', 'codes')
    expect(colour(5).value).toBe('#123456')
  })

  it('keeps a light that was chosen and then hidden, once it is applied', async () => {
    await greyWithCodes()
    choose('Type', 'hillshade')
    slide('Direction', '90')
    choose('Type', 'grey')

    expect(usable()).toBe(true)
    apply()
    await act(async () => {})
    expect(requests).toEqual([])
    expect(usable()).toBe(false)
    back()
    openAgain()
    choose('Type', 'hillshade')

    expect(slider('Direction')).toHaveValue('90')
  })

  it.each(['codes', 'hillshade'])('has no change after only a look at %s', async (kind) => {
    await greyWithCodes()

    choose('Type', kind)
    choose('Type', 'grey')

    expect(usable()).toBe(false)
    back()
    expect(question()).not.toBeInTheDocument()
  })
})

describe('the type of the map, or of the change that is loading', () => {
  it.each(['rgb', 'codes', 'hillshade', 'automatic'])(
    'gives its band and range again after %s',
    async (other) => {
      show()
      await giveNumbers({ codes: [1, 5] })
      choose('Type', 'grey')
      choose('Band', '2')
      await giveNumbers({ codes: [1, 5] })
      choose('Range', 'minmax')
      apply()
      await draw()

      choose('Type', other)
      choose('Type', 'grey')

      expect(select('Band')).toHaveValue('2')
      expect(select('Range')).toHaveValue('minmax')
      expect(usable()).toBe(false)
    },
  )

  it('starts from the change that is loading, not from the map', async () => {
    await grey()
    choose('Band', '2')
    apply()

    choose('Type', 'rgb')
    choose('Type', 'grey')

    expect(select('Band')).toHaveValue('2')
    expect(usable()).toBe(false)
  })

  it.each([
    ['codes', () => pick(5, '#123456'), () => expect(colour(5).value).toBe('#123456')],
    [
      'hillshade',
      () => slide('Direction', '90'),
      () => expect(slider('Direction')).toHaveValue('90'),
    ],
  ])('keeps what was chosen for the %s of the map', async (kind, change, check) => {
    show()
    await giveNumbers({ codes: [1, 5] })
    choose('Type', kind)
    apply()
    await draw()

    change()
    choose('Type', 'grey')
    choose('Type', kind)

    check()
    expect(usable()).toBe(true)
  })

  // The loading change then has the numbers of all colours.
  it('has the calculated numbers of a fixed range that is loading', async () => {
    show()
    choose('Type', 'rgb')
    await last().answer(numbers(2))
    await requests[0].answer(numbers(1))
    type('Green maximum', '50')
    leave('Green maximum')
    apply()
    await giveNumbers()

    for (const text of ['7', '6']) {
      type('Red minimum', text)
      leave('Red minimum')
    }

    expect(usable()).toBe(false)
  })

  it('does not react to the pointer on an Apply that cannot be used', () => {
    show()

    expect(button('Apply')).toHaveClass('hover:border-line')
  })
})

describe('the section "Layer rendering"', () => {
  const sliders = [
    ['Opacity', '0', '100', '1', '100', '100%'],
    ['Brightness', '-100', '100', '1', '0', '0'],
    ['Contrast', '-100', '100', '1', '0', '0'],
    ['Gamma', '0.1', '3', '0.1', '1', '1.0'],
    ['Saturation', '-100', '100', '1', '0', '0'],
  ]
  const valueOf = (name: string) => screen.getByTestId(`${name} value`)

  it('is below "Band rendering", with five sliders, also for Automatic', () => {
    show()

    const section = screen.getByRole('region', { name: 'Layer rendering' })
    expect(screen.getByRole('heading', { name: 'Layer rendering' })).toBeInTheDocument()
    expect(
      screen.getByRole('region', { name: 'Band rendering' }).compareDocumentPosition(section),
    ).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(section.compareDocumentPosition(button('Apply'))).toBe(Node.DOCUMENT_POSITION_FOLLOWING)
    expect(select('Type')).toHaveValue('automatic')
    expect(within(section).getAllByRole('slider')).toHaveLength(5)
    for (const [name, min, max, step, start, text] of sliders) {
      // A range input of the browser, so the keyboard works.
      expect(slider(name)).toHaveAttribute('type', 'range')
      expect(slider(name)).toHaveAttribute('min', min)
      expect(slider(name)).toHaveAttribute('max', max)
      expect(slider(name)).toHaveAttribute('step', step)
      expect(slider(name)).toHaveValue(start)
      expect(valueOf(name)).toHaveTextContent(text)
      // The focus frame must not cover the label above.
      expect(slider(name)).toHaveClass('-outline-offset-2')
    }
  })

  // A screen reader says the value of the slider, not the text above it.
  it('gives a screen reader the value with its unit', () => {
    show()

    expect(slider('Opacity')).toHaveAttribute('aria-valuetext', '100%')
    expect(slider('Gamma')).toHaveAttribute('aria-valuetext', '1.0')
    slide('Opacity', '40')
    expect(slider('Opacity')).toHaveAttribute('aria-valuetext', '40%')
  })

  it('changes the map only with Apply, which gives all five values', async () => {
    await grey()

    slide('Opacity', '40')
    slide('Brightness', '-10')
    slide('Contrast', '20')
    slide('Gamma', '2')
    slide('Saturation', '50')

    expect(valueOf('Opacity')).toHaveTextContent('40%')
    expect(valueOf('Brightness')).toHaveTextContent('-10')
    expect(valueOf('Gamma')).toHaveTextContent('2.0')
    expect(onApply).not.toHaveBeenCalled()

    apply()

    expect(onApply).toHaveBeenCalledExactlyOnceWith(
      expect.objectContaining({
        rendering: { opacity: 40, brightness: -10, contrast: 20, gamma: 2, saturation: 50 },
      }),
    )
    await act(async () => {})
    expect(requests).toEqual([])
    expect(usable()).toBe(false)
    expect(slider('Opacity')).toHaveValue('40')
  })

  it('cannot use Apply when a slider is moved back', () => {
    show()

    slide('Contrast', '20')
    expect(usable()).toBe(true)
    slide('Contrast', '0')

    expect(usable()).toBe(false)
  })

  it('keeps a wrong number and its message while a slider moves', async () => {
    await grey()
    type('Max', '1')
    leave('Max')

    slide('Opacity', '40')

    expect(field('Max')).toHaveValue('1')
    expect(screen.getByRole('alert')).toHaveTextContent('The minimum must be lower')
    expect(usable()).toBe(false)
  })

  it('asks before "Reset" when only a slider was applied', () => {
    show()
    slide('Opacity', '40')
    apply()

    press('Reset')

    expect(screen.getByRole('dialog', { name: resetQuestion })).toBeInTheDocument()
    answerWith('Reset')
    expect(slider('Opacity')).toHaveValue('100')
    press('Reset')
    expect(question()).not.toBeInTheDocument()
  })

  it('gives the start values with "Reset" without a question before Apply', () => {
    show()
    slide('Opacity', '40')

    press('Reset')

    expect(question()).not.toBeInTheDocument()
    expect(slider('Opacity')).toHaveValue('100')
  })

  it('asks before "←" when only a slider was moved', () => {
    show()
    slide('Saturation', '-100')

    back()

    expect(screen.getByRole('dialog', { name: discard })).toBeInTheDocument()
    expect(onClose).not.toHaveBeenCalled()
  })

  it('keeps the sliders after a failure, and Apply sends them again', async () => {
    show()
    choose('Type', 'grey')
    slide('Opacity', '40')
    apply()
    await giveNumbers()
    await last().fail()

    expect(slider('Opacity')).toHaveValue('40')
    expect(usable()).toBe(true)
    apply()
    await act(async () => {})
    await last().answer(answer)

    expect(slider('Opacity')).toHaveValue('40')
    expect(usable()).toBe(false)
  })

  it('has the sliders of the loading change when it is opened again', async () => {
    show()
    choose('Type', 'grey')
    slide('Opacity', '40')
    apply()

    slide('Opacity', '100')
    back()
    answerWith('Discard')
    openAgain()

    expect(slider('Opacity')).toHaveValue('40')
    expect(screen.getByText('Loading…')).toBeInTheDocument()
  })
})

describe('a band or range that was chosen between grey and colour ramp', () => {
  it.each([
    ['grey', 'ramp'],
    ['ramp', 'grey'],
  ])('stays from the %s of the map to %s and back', async (of, other) => {
    await (of === 'grey' ? grey() : ramp())

    choose('Type', other)
    choose('Band', '2')
    choose('Type', of)
    expect(select('Band')).toHaveValue('2')

    choose('Band', '1')
    choose('Type', other)
    choose('Range', 'minmax')
    choose('Type', of)
    expect(select('Band')).toHaveValue('1')
    expect(select('Range')).toHaveValue('minmax')
  })

  it('has the colours of the ramp of the map with the new band', async () => {
    await ramp()
    choose('Ramp', 'magma')
    await lastDisplay()
    await draw()

    choose('Type', 'grey')
    choose('Band', '2')
    choose('Type', 'ramp')

    expect(select('Ramp')).toHaveValue('magma')
    expect(select('Band')).toHaveValue('2')
  })

  it('gives the band and range of the map again, when none was chosen', async () => {
    await grey()

    choose('Type', 'ramp')
    choose('Type', 'grey')

    expect(usable()).toBe(false)
  })
})
