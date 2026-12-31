import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useEffect, useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Ndvi, NdviBands } from '../../shared/api.ts'
import type { ClassColours } from './classColours.ts'
import type { Layer } from './layers.ts'
import NdviTab from './NdviTab.tsx'
import { useParcels, type Parcels } from './parcels.ts'
import { firstRendering } from './rendering.ts'

function layer(id: string, more: Partial<Layer> = {}, names: string[] = []): Layer {
  return {
    image: {
      id,
      original_name: `${id}.tif`,
      uploaded_at: '2026-12-25T08:30:15Z',
      file_size: 1000,
      width: 100,
      height: 100,
      band_count: 4,
      band_names: names,
      data_type: 'UInt16',
      nodata: null,
      crs: null,
      pixel_size: null,
      bands_assumed: false,
    },
    visible: true,
    placement: {
      placed: true,
      crs: 'EPSG:32651',
      source: 'geotransform',
      approximate: false,
      extent: [1000, 1000, 2000, 2000],
      min_zoom: 1,
      max_zoom: 15,
      tiles: '/t',
    },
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
// The rows of the band table of the design.
const unmarked: NdviBands = { ...named, confirm: true }
const twoUnmarked: NdviBands = { ...named, bands: [1, 2], red: null, nir: null, confirm: true }
const marked: NdviBands = { ...named, nir: null, confirm: true }
const none = (reason: NdviBands['reason']): NdviBands => ({
  available: false,
  reason,
  bands: [],
  red: null,
  nir: null,
  confirm: false,
})

const numbers: Ndvi = {
  mean: 0.5612,
  min: 0.12,
  max: 0.8765,
  stddev: 0.14,
  pixels: 1000,
  valid: 1000,
  classes: [0, 40, 280, 680],
  picture: {
    png: 'aGVsbG8=',
    extent: [1100, 1100, 1200, 1200],
    colors: ['#2563eb', '#d6a15c', '#c7e34b', '#15803d'],
  },
}

const checkNote = 'Check that these are the red and near infrared bands.'
const cloudNote = 'Cloud counts as bare soil and lowers the score.'
const emptyText = 'Draw a parcel to see its NDVI.'

let bands: Record<string, NdviBands | number>
let replies: Response[] // to the requests for NDVI, in order; else no answer

beforeEach(() => {
  bands = { a: named, b: named }
  replies = []
  vi.stubGlobal(
    'fetch',
    vi.fn<typeof fetch>((url, init) => {
      if (init?.method === 'POST') {
        const reply = replies.shift()
        return reply ? Promise.resolve(reply) : new Promise<Response>(() => {})
      }
      const answer = bands[String(url).split('/')[3]]
      return Promise.resolve(
        typeof answer === 'number'
          ? Response.json({}, { status: answer })
          : Response.json(answer),
      )
    }),
  )
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

let parcels: Parcels
const onDraw = vi.fn()
const onCancelDrawing = vi.fn()
const onZoomParcel = vi.fn()

interface Options {
  layers?: Layer[]
  mapReady?: boolean
  drawing?: boolean
  hidden?: boolean
}

function Holder({ layers = [layer('a')], mapReady = true, drawing = false, hidden }: Options) {
  const held = useParcels(layers)
  const [colours, setColours] = useState({ on: true, opacity: 70 })
  const [classColours, setClassColours] = useState<ClassColours>({})
  useEffect(() => held.open(), [held])
  // For the test, which adds parcels as the map does.
  useEffect(() => {
    parcels = held
  })
  return (
    <NdviTab
      layers={layers}
      parcels={held}
      mapReady={mapReady}
      drawing={drawing}
      onDraw={onDraw}
      onCancelDrawing={onCancelDrawing}
      onZoomParcel={onZoomParcel}
      colours={colours}
      onColours={setColours}
      classColours={classColours}
      onClassColours={setClassColours}
      hidden={hidden}
    />
  )
}

async function show(options: Options = {}) {
  vi.clearAllMocks()
  const user = userEvent.setup()
  const view = render(<Holder {...options} />)
  await act(async () => {})
  return { user, ...view }
}

// A parcel inside the image, with its answer.
async function addParcel(more: Partial<Ndvi> | Response | null = {}, area = 124_000) {
  if (more) replies.push(more instanceof Response ? more : Response.json({ ...numbers, ...more }))
  await act(async () =>
    parcels.add(
      [
        [1100, 1100],
        [1200, 1100],
        [1200, 1200],
      ],
      area,
    ),
  )
}

const image = () => screen.getByRole('combobox', { name: 'Image' })
const red = () => screen.getByRole('combobox', { name: 'Red' })
const nir = () => screen.getByRole('combobox', { name: 'Near infrared' })
const useButton = () => screen.queryByRole('button', { name: 'Use these bands' })
const drawButton = () => screen.getByRole('button', { name: /^(Draw a parcel|Cancel the drawing)$/ })
const parcel = (n = 1) => screen.getByRole('listitem', { name: `Parcel ${n}` })
const text = (element: HTMLElement) => element.textContent!.replace(/\s+/g, ' ')

describe('the image and its bands', () => {
  it('lists the layers, and greys out those that cannot be measured with the reason', async () => {
    bands = { a: none('one_band'), b: none('no_nir'), c: named, d: none('no_position') }
    await show({
      layers: [
        layer('a'),
        layer('b'),
        layer('c'),
        layer('d'),
        layer('e', { placement: { placed: false, reason: 'no_crs' } }),
      ],
    })

    const options = within(image()).getAllByRole<HTMLOptionElement>('option')
    expect(options.map((o) => [o.textContent, o.disabled])).toEqual([
      ['a.tif (NDVI needs a red and a near infrared band. This image has 1 band.)', true],
      ['b.tif (This image has no near infrared band.)', true],
      ['c.tif', false],
      ['d.tif (NDVI needs an exact position on the map.)', true],
      ['e.tif (No CRS detected)', true],
    ])
    expect(image()).toHaveValue('c')
  })

  it('uses named bands at once, without a note or a button', async () => {
    await show({ layers: [layer('a', {}, ['blue', 'green', 'red', 'nir'])] })

    expect(red()).toHaveValue('3')
    expect(red()).toHaveDisplayValue('3 (red)')
    expect(nir()).toHaveDisplayValue('4 (nir)')
    expect(screen.queryByText(checkNote)).not.toBeInTheDocument()
    expect(useButton()).not.toBeInTheDocument()
    expect(drawButton()).not.toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByText(cloudNote)).toBeInTheDocument()
  })

  it.each([
    ['4 unmarked bands', unmarked, '3', '4'],
    ['2 unmarked bands', twoUnmarked, '', ''],
    ['marked bands without nir', marked, '3', ''],
  ])('waits for "Use these bands" for %s', async (_, answer, r, n) => {
    bands.a = answer
    const { user } = await show()

    expect(red()).toHaveValue(r)
    expect(nir()).toHaveValue(n)
    expect(screen.getByText(checkNote)).toBeInTheDocument()
    expect(screen.getByText('Choose the bands first.')).toBeInTheDocument()
    expect(drawButton()).toHaveAttribute('aria-disabled', 'true')
    await user.click(drawButton())
    expect(onDraw).not.toHaveBeenCalled()
    expect(useButton()).toHaveAttribute('aria-disabled', String(!r || !n))

    await user.selectOptions(red(), '1')
    await user.selectOptions(nir(), '2')
    await user.click(useButton()!)

    expect(useButton()).not.toBeInTheDocument()
    expect(screen.queryByText(checkNote)).not.toBeInTheDocument()
    await user.click(drawButton())
    expect(onDraw).toHaveBeenCalledOnce()
    // Another band asks again.
    await user.selectOptions(red(), '2')
    expect(useButton()).toBeInTheDocument()
  })

  it('has the cloud note also without an image', async () => {
    await show({ layers: [] })
    expect(screen.getByText(cloudNote)).toBeInTheDocument()
    expect(screen.queryByRole('combobox', { name: 'Red' })).not.toBeInTheDocument()
  })

  it('says when the bands could not be loaded, and tries again', async () => {
    bands.a = 500
    const { user } = await show()
    expect(screen.getByRole('alert')).toHaveTextContent('The bands could not be loaded.')

    bands.a = named
    await user.click(screen.getByRole('button', { name: 'Try again' }))

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(image()).toHaveValue('a')
  })
})

describe('"Draw a parcel"', () => {
  it('draws, and can cancel the drawing', async () => {
    const { user, rerender } = await show()
    await user.click(screen.getByRole('button', { name: 'Draw a parcel' }))
    expect(onDraw).toHaveBeenCalledOnce()

    rerender(<Holder drawing />)
    expect(screen.getByText('Click the corners. Double-click to finish.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Cancel the drawing' }))
    expect(onCancelDrawing).toHaveBeenCalledOnce()
    expect(onDraw).toHaveBeenCalledOnce()
  })

  it.each([
    ['The map is not ready.', { mapReady: false }],
    ['No layer can be measured.', { layers: [] }],
  ])('is disabled with "%s"', async (reason, options) => {
    const { user } = await show(options)

    expect(drawButton()).toHaveAttribute('aria-disabled', 'true')
    expect(drawButton()).toHaveAccessibleDescription(reason)
    await user.click(drawButton())
    expect(onDraw).not.toHaveBeenCalled()
  })

  it('shows no image while none is chosen', async () => {
    await show({ layers: [layer('x', { placement: 'loading' }), layer('a')] })
    expect(image()).toHaveValue('')
  })

  it.each([
    ['loading', 'Loading…'],
    ['failed', 'The map position could not be loaded.'],
  ] as const)('is disabled while the chosen layer is %s again', async (placement, reason) => {
    const { rerender } = await show()

    rerender(<Holder layers={[layer('a', { placement })]} />)

    expect(drawButton()).toHaveAttribute('aria-disabled', 'true')
    expect(drawButton()).toHaveAccessibleDescription(reason)
  })

  it('keeps the image and the bands as they are during a drawing', async () => {
    const { user, rerender } = await show()
    await user.selectOptions(red(), '1')

    rerender(<Holder drawing />)

    for (const field of [image(), red(), nir()]) expect(field).toBeDisabled()
    expect(useButton()).toHaveAttribute('aria-disabled', 'true')
    await user.click(useButton()!)
    expect(useButton()).toBeInTheDocument()
  })

  it('says "Loading…" while a layer can still be measured', async () => {
    await show({ layers: [layer('a', { placement: 'loading' })] })
    expect(drawButton()).toHaveAccessibleDescription('Loading…')
  })
})

describe('the list of parcels', () => {
  it('says how to start without a parcel', async () => {
    await show()
    expect(screen.getByText(emptyText)).toBeInTheDocument()
  })

  it('has the hectares, a zoom button and a remove button', async () => {
    const { user } = await show()
    await addParcel({}, 124_000)
    await addParcel({}, 42_345)

    expect(screen.queryByText(emptyText)).not.toBeInTheDocument()
    expect(parcel(1)).toHaveTextContent('12.4 ha')
    expect(parcel(2)).toHaveTextContent('4.23 ha')
    await user.click(screen.getByRole('button', { name: 'Zoom to parcel 2' }))
    expect(onZoomParcel).toHaveBeenCalledExactlyOnceWith(2)

    await user.click(screen.getByRole('button', { name: 'Remove parcel 1' }))
    expect(screen.queryByRole('listitem', { name: 'Parcel 1' })).not.toBeInTheDocument()
    expect(parcel(2)).toBeInTheDocument()
  })

  it('has all numbers of a result', async () => {
    await show()
    await addParcel()

    const shown = text(parcel())
    expect(shown).toContain('a.tif')
    expect(shown).toContain('0.56')
    expect(shown).toContain('Dense plants')
    expect(shown).toContain('Low 0.12')
    expect(shown).toContain('High 0.88')
    expect(shown).toContain('SD 0.14')
    expect(shown).toContain('Pixels with data: 100%')
    for (const share of [
      'Water 0%',
      'Bare soil, buildings or cloud 4%',
      'Thin or stressed plants 28%',
      'Dense plants 68%',
    ]) {
      expect(within(parcel()).getByText(share)).toBeInTheDocument()
    }
    expect(shown).not.toContain('of this parcel has data')
  })

  it.each([
    [-0.01, 'Water'],
    [0, 'Bare soil, buildings or cloud'],
    [0.2, 'Thin or stressed plants'],
    [0.4999, 'Thin or stressed plants'],
    [0.5, 'Dense plants'],
  ])('names the class of the average %d', async (mean, name) => {
    await show()
    await addParcel({ mean })
    expect(within(parcel()).getByRole('button', { expanded: true })).toHaveTextContent(name)
  })

  it('says a small share as <1%', async () => {
    await show()
    await addParcel({ classes: [1, 0, 0, 999] })
    expect(within(parcel()).getByText('Water <1%')).toBeInTheDocument()
    expect(within(parcel()).getByText('Dense plants 100%')).toBeInTheDocument()
  })

  it.each([
    [996, '99%', false],
    [800, '80%', false],
    [799, '79%', true],
  ])('rounds %d of 1000 pixels down, and warns below 80%%', async (valid, share, warns) => {
    await show()
    await addParcel({ valid, classes: [valid, 0, 0, 0] })

    expect(parcel()).toHaveTextContent(`Pixels with data: ${share}`)
    const warning = `Only ${share} of this parcel has data.`
    expect(screen.queryByText(warning) !== null).toBe(warns)
  })

  const noData = { mean: null, min: null, max: null, stddev: null, valid: 0 }

  it.each([
    ['This parcel is smaller than one pixel.', { ...noData, pixels: 0 }],
    ['This parcel has no data in this image.', { ...noData, pixels: 50 }],
  ])('says "%s"', async (message, answer) => {
    await show()
    await addParcel(answer)
    expect(parcel()).toHaveTextContent(message)
    expect(parcel()).not.toHaveTextContent('Low')
  })

  it('says "Outside this image", and "Loading…" while it waits', async () => {
    await show()
    await act(async () =>
      parcels.add(
        [
          [5000, 5000],
          [5100, 5000],
          [5100, 5100],
        ],
        100,
      ),
    )
    await addParcel(null)

    expect(parcel(1)).toHaveTextContent('Outside this image')
    expect(parcel(2)).toHaveTextContent('Loading…')
  })

  it('shows the message of the server, without "Try again"', async () => {
    await show()
    const error = 'The outline crosses itself. Draw it again.'
    await addParcel(Response.json({ error }, { status: 400 }))

    expect(within(parcel()).getByRole('alert')).toHaveTextContent(error)
    expect(within(parcel()).queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument()
  })

  it('offers "Try again" after a 500, not for a removed layer', async () => {
    const { user, rerender } = await show()
    await addParcel(Response.json({}, { status: 500 }))
    const failed = 'The NDVI could not be calculated. Please try again.'
    expect(within(parcel()).getByRole('alert')).toHaveTextContent(failed)

    replies.push(Response.json({}, { status: 500 }))
    await user.click(screen.getByRole('button', { name: 'Try again' }))
    expect(within(parcel()).getByRole('alert')).toHaveTextContent(failed)

    rerender(<Holder layers={[]} />)
    expect(parcel()).toHaveTextContent('a.tif')
    expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument()
  })

  it('opens the newest result, and each can be opened and closed with the keyboard', async () => {
    const { user } = await show({ layers: [layer('a'), layer('b')] })
    await addParcel({ mean: 0.3 })
    replies.push(Response.json({ ...numbers, mean: 0.6 }))
    await user.selectOptions(image(), 'b')

    const head = (name: string) => within(parcel()).getByRole('button', { name: RegExp(name) })
    expect(head('a.tif')).toHaveAttribute('aria-expanded', 'false')
    expect(head('b.tif')).toHaveAttribute('aria-expanded', 'true')
    // A closed one still shows its average and class.
    expect(head('a.tif')).toHaveTextContent('0.30')
    expect(head('a.tif')).toHaveTextContent('Thin or stressed plants')
    expect(within(parcel()).getAllByText(/Pixels with data/)).toHaveLength(1)

    head('a.tif').focus()
    await user.keyboard('{Enter}')
    expect(head('a.tif')).toHaveAttribute('aria-expanded', 'true')
    expect(within(parcel()).getAllByText(/Pixels with data/)).toHaveLength(2)
    await user.keyboard(' ')
    expect(head('a.tif')).toHaveAttribute('aria-expanded', 'false')
  })

  it('cannot draw while the fields show other bands than those in use', async () => {
    const { user } = await show()

    await user.selectOptions(red(), '1')

    expect(drawButton()).toHaveAttribute('aria-disabled', 'true')
    expect(drawButton()).toHaveAccessibleDescription('Choose the bands first.')
    await user.click(drawButton())
    expect(onDraw).not.toHaveBeenCalled()
    await user.click(useButton()!)
    await user.click(drawButton())
    expect(onDraw).toHaveBeenCalledOnce()
  })

  it('offers no new try with the old bands while the fields show others', async () => {
    const { user } = await show()
    await addParcel(Response.json({}, { status: 500 }))
    const retry = () => screen.queryByRole('button', { name: 'Try again' })

    await user.selectOptions(red(), '1')
    expect(retry()).not.toBeInTheDocument()
    await user.selectOptions(red(), '3')
    expect(retry()).toBeInTheDocument()
  })
})

describe('the colours of the parcels', () => {
  const colourSwitch = () => screen.queryByRole('checkbox', { name: 'Colour the parcels' })
  const slider = () => screen.queryByRole('slider', { name: 'Opacity' })
  const cannot = 'This parcel cannot be coloured.'
  // The colour of the square before each class, or nothing.
  const squares = () =>
    within(parcel())
      .getAllByRole('listitem')
      .map((item) => item.querySelector<HTMLElement>('[aria-hidden] > span')?.style.backgroundColor)
  const colours = [
    'rgb(37, 99, 235)',
    'rgb(214, 161, 92)',
    'rgb(199, 227, 75)',
    'rgb(21, 128, 61)',
  ]

  it('has no switch and no slider without a parcel', async () => {
    const { user } = await show()
    expect(colourSwitch()).not.toBeInTheDocument()
    expect(slider()).not.toBeInTheDocument()

    await addParcel()
    expect(colourSwitch()).toBeChecked()
    expect(slider()).toHaveValue('70')
    expect(slider()).toHaveAttribute('min', '0')
    expect(slider()).toHaveAttribute('max', '100')
    expect(slider()).toHaveAttribute('step', '1')
    expect(slider()).toHaveAttribute('aria-valuetext', '70%')

    await user.click(screen.getByRole('button', { name: 'Remove parcel 1' }))
    expect(colourSwitch()).not.toBeInTheDocument()
    expect(slider()).not.toBeInTheDocument()
  })

  it('has a switch for the keyboard that hides the slider, and keeps its value', async () => {
    const { user } = await show()
    await addParcel()
    fireEvent.change(slider()!, { target: { value: '40' } })
    expect(screen.getByText('40%')).toBeInTheDocument()

    // From the button before it, Tab reaches the switch and then the slider.
    drawButton().focus()
    await user.tab()
    expect(colourSwitch()).toHaveFocus()
    await user.tab()
    expect(slider()).toHaveFocus()
    await user.tab({ shift: true })
    await user.keyboard(' ')
    expect(colourSwitch()).not.toBeChecked()
    expect(slider()).not.toBeInTheDocument()

    await user.keyboard(' ')
    expect(slider()).toHaveValue('40')
  })

  it('has a square in the colour of each class, also with the switch off', async () => {
    const { user } = await show()
    await addParcel()
    expect(squares()).toEqual(colours)

    await user.click(colourSwitch()!)
    expect(squares()).toEqual(colours)
  })

  it('takes the colours of the squares from the answer', async () => {
    await show()
    await addParcel({
      picture: { ...numbers.picture!, colors: ['#000001', '#000002', '#000003', '#000004'] },
    })
    expect(squares()).toEqual([1, 2, 3, 4].map((i) => `rgb(0, 0, ${i})`))
  })

  it('says when a result has numbers but no picture, while the switch is on', async () => {
    const { user } = await show()
    await addParcel({ picture: null })

    expect(parcel()).toHaveTextContent(cannot)
    expect(squares()).toEqual([undefined, undefined, undefined, undefined])
    await user.click(colourSwitch()!)
    expect(parcel()).not.toHaveTextContent(cannot)
    await user.click(colourSwitch()!)
    expect(parcel()).toHaveTextContent(cannot)
    // Also when the result is closed.
    await user.click(within(parcel()).getByRole('button', { expanded: true }))
    expect(parcel()).toHaveTextContent(cannot)
  })

  it.each([
    ['a result with a picture', {}],
    ['a result without data', { valid: 0, picture: null }],
    ['a failure', Response.json({}, { status: 500 })],
    ['a result that is loading', null],
  ])('has no such note for %s', async (_, answer) => {
    await show()
    await addParcel(answer)
    expect(parcel()).not.toHaveTextContent(cannot)
  })
})

describe('the colours of the classes', () => {
  const WATER = 'Change the colour of Water'
  const category = (name = WATER, n = 1) => within(parcel(n)).getByRole('button', { name })
  const popup = () => screen.queryByRole('dialog')
  const code = () => screen.getByRole<HTMLInputElement>('textbox', { name: 'Code' })
  const brightness = () => screen.getByRole('slider', { name: 'Brightness' })
  const reset = () => screen.queryByRole('button', { name: 'Reset colours' })
  const square = (name = WATER, n = 1) =>
    category(name, n)
      .closest('li')!
      .querySelector<HTMLElement>('[aria-hidden] > span')!.style.backgroundColor
  const type = async (user: ReturnType<typeof userEvent.setup>, value: string) => {
    await user.clear(code())
    await user.type(code(), value)
  }
  // jsdom has no popover: this is the event of the browser when it closes one.
  const closedByBrowser = () =>
    fireEvent(popup()!, Object.assign(new Event('toggle'), { newState: 'closed' }))

  beforeEach(() => {
    // jsdom hides a popover, and cannot show one.
    HTMLElement.prototype.showPopover = function (this: HTMLElement) {
      this.style.display = 'block'
    }
  })
  afterEach(() => {
    delete (HTMLElement.prototype as Partial<HTMLElement>).showPopover
  })

  const colourSwitch = () => screen.getByRole('checkbox', { name: 'Colour the parcels' })
  const switchRow = () => colourSwitch().closest('label')!.parentElement!

  async function open(options: Options = {}) {
    const shown = await show(options)
    await addParcel()
    await shown.user.click(category())
    return shown
  }

  it('makes a button of each category, and leaves its text to be read', async () => {
    await show()
    await addParcel()

    for (const name of [
      'Water',
      'Bare soil, buildings or cloud',
      'Thin or stressed plants',
      'Dense plants',
    ]) {
      const button = category(`Change the colour of ${name}`)
      expect(button).toHaveAttribute('aria-haspopup', 'dialog')
      expect(button).toHaveAttribute('type', 'button')
    }
    expect(within(parcel()).getByText('Water 0%')).toBeInTheDocument()
    expect(popup()).not.toBeInTheDocument()
  })

  it('makes no button without a picture', async () => {
    await show()
    await addParcel({ picture: null })
    expect(screen.queryByRole('button', { name: WATER })).not.toBeInTheDocument()
    expect(within(parcel()).getByText('Water 0%')).toBeInTheDocument()
  })

  it('opens a popover with the present colour', async () => {
    await open()

    expect(popup()).toHaveAttribute('popover', 'auto')
    expect(popup()).toHaveAccessibleName('Water')
    expect(code()).toHaveValue('#2563eb')
    expect(brightness()).toHaveValue('92')
    expect(popup()!.querySelector('.w-color-wheel')).toHaveAttribute('tabindex', '-1')
    // Inside the viewer: nothing outside its dialog can be pressed.
    expect(screen.getByRole('listitem', { name: 'Parcel 1' }).closest('div')).toContainElement(
      popup(),
    )
  })

  it.each(['#ff0000', 'ff0000', '#FF0000'])(
    'takes the code %s, for every parcel and without a request',
    async (typed) => {
      const { user } = await show()
      await addParcel()
      await addParcel()
      await user.click(within(parcel(1)).getByRole('button', { name: /a\.tif/ }))
      await user.click(within(parcel(1)).getByRole('button', { name: /a\.tif/ }))
      await user.click(category())
      const sent = vi.mocked(fetch).mock.calls.length

      await type(user, typed)

      expect(square(WATER, 1)).toBe('rgb(255, 0, 0)')
      expect(square(WATER, 2)).toBe('rgb(255, 0, 0)')
      expect(code()).toHaveValue(typed)
      expect(vi.mocked(fetch).mock.calls).toHaveLength(sent)
      expect(within(parcel()).getByText('Water 0%')).toBeInTheDocument()
    },
  )

  it.each(['#ff00', 'red', '#ff000g', '#ff00000'])(
    'changes nothing for the code %s',
    async (typed) => {
      const { user } = await open()
      await user.clear(code())
      // At once: on its way, a longer code is a valid one.
      fireEvent.change(code(), { target: { value: typed } })

      expect(code()).toHaveValue(typed)
      expect(square()).toBe('rgb(37, 99, 235)')
    },
  )

  it('changes the brightness with the slider, and keeps the hue at black', async () => {
    await open()

    fireEvent.change(brightness(), { target: { value: '0' } })
    expect(square()).toBe('rgb(0, 0, 0)')
    expect(code()).toHaveValue('#000000')

    fireEvent.change(brightness(), { target: { value: '100' } })
    const [r, g, b] = [1, 3, 5].map((at) => parseInt(code().value.slice(at, at + 2), 16))
    expect(b).toBe(255)
    expect(r).toBeLessThan(g)
    expect(g).toBeLessThan(b)
  })

  it('changes the hue and saturation with the wheel', async () => {
    await open()
    const wheel = popup()!.querySelector<HTMLElement>('.w-color-wheel')!
    vi.spyOn(wheel, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 176, 176))

    // The edge of the wheel: full saturation, at the same brightness.
    fireEvent.mouseDown(wheel, { clientX: 176, clientY: 88, buttons: 1 })
    fireEvent.mouseUp(window)

    const parts = [1, 3, 5].map((at) => parseInt(code().value.slice(at, at + 2), 16))
    expect(Math.min(...parts)).toBe(0)
    expect(Math.max(...parts)).toBe(235)
    expect(square()).toBe(`rgb(${parts.join(', ')})`)
  })

  it('works with the keyboard only, and Escape closes it and not the viewer', async () => {
    const { user } = await show()
    await addParcel()
    category().focus()

    await user.keyboard('{Enter}')
    expect(brightness()).toHaveFocus()
    await user.tab()
    expect(code()).toHaveFocus()
    await type(user, '#00ff00')
    const escape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    act(() => void code().dispatchEvent(escape))

    // Else the dialog of the viewer would close.
    expect(escape.defaultPrevented).toBe(true)
    expect(popup()).not.toBeInTheDocument()
    expect(category()).toHaveFocus()
    expect(square()).toBe('rgb(0, 255, 0)')
    // Without a popup, Escape is not taken.
    expect(fireEvent.keyDown(category(), { key: 'Escape' })).toBe(true)
  })

  it('gives the focus back with Escape when nothing has it, as after the wheel', async () => {
    await open()
    ;(document.activeElement as HTMLElement).blur()

    fireEvent.keyDown(document.body, { key: 'Escape' })

    expect(popup()).not.toBeInTheDocument()
    expect(category()).toHaveFocus()
  })

  // The popup is there before the browser acts on the press, and the button names
  // it then: the browser would close what has just opened.
  it('takes the press for itself', async () => {
    await show()
    await addParcel()
    expect(fireEvent.click(category())).toBe(false)
    expect(popup()).toBeInTheDocument()
    expect(fireEvent.click(category())).toBe(false)
    expect(popup()).not.toBeInTheDocument()
  })

  it('closes with a second click on the category', async () => {
    const { user } = await open()
    // The browser does not close a popover for a press on its own button.
    expect(category()).toHaveAttribute('popovertarget', popup()!.id)

    await user.click(category())

    expect(popup()).not.toBeInTheDocument()
  })

  it('opens for another category, with its colour', async () => {
    const { user } = await open()
    const dense = 'Change the colour of Dense plants'
    expect(category(dense)).not.toHaveAttribute('popovertarget')

    await user.click(category(dense))

    expect(popup()).toHaveAccessibleName('Dense plants')
    expect(code()).toHaveValue('#15803d')
  })

  it('is gone when the browser closes it, and opens again', async () => {
    const { user } = await open()

    closedByBrowser()

    expect(popup()).not.toBeInTheDocument()
    await user.click(category())
    expect(popup()).toBeInTheDocument()
  })

  it('closes when Tab leaves it, and the focus goes on from the category', async () => {
    const { user } = await open()
    code().focus()

    await user.tab()

    expect(popup()).not.toBeInTheDocument()
    expect(category('Change the colour of Bare soil, buildings or cloud')).toHaveFocus()
  })

  it('closes with Shift and Tab from its start, back to the category', async () => {
    const { user } = await open()
    brightness().focus()

    await user.tab({ shift: true })

    expect(popup()).not.toBeInTheDocument()
    expect(category()).toHaveFocus()
  })

  it('closes when the list scrolls, not when the popup does', async () => {
    await open()

    fireEvent.scroll(popup()!)
    expect(popup()).toBeInTheDocument()

    fireEvent.scroll(parcel().parentElement!)
    expect(popup()).not.toBeInTheDocument()
    expect(category()).toHaveFocus()
  })

  it('closes when its tab is hidden', async () => {
    const { rerender } = await open()

    rerender(<Holder hidden />)

    expect(popup()).not.toBeInTheDocument()
    rerender(<Holder />)
    expect(popup()).not.toBeInTheDocument()
  })

  it('closes when its category is gone', async () => {
    const { user } = await open()

    await user.click(within(parcel()).getByRole('button', { name: /a\.tif/ }))

    expect(popup()).not.toBeInTheDocument()
  })

  it('stays inside the window', async () => {
    const rect = vi
      .spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockImplementation(function (this: HTMLElement) {
        if (this.getAttribute('popover')) return new DOMRect(0, 0, 208, 320)
        return new DOMRect(700, window.innerHeight - 40, 300, 32)
      })

    await open()

    expect(popup()!.style.left).toBe(`${window.innerWidth - 208}px`)
    expect(popup()!.style.top).toBe(`${window.innerHeight - 320}px`)
    rect.mockRestore()
  })

  it('opens beside its category', async () => {
    const rect = vi
      .spyOn(HTMLElement.prototype, 'getBoundingClientRect')
      .mockImplementation(function (this: HTMLElement) {
        if (this.getAttribute('popover')) return new DOMRect(0, 0, 208, 320)
        return new DOMRect(10, 100, 290, 32)
      })

    await open()

    expect(popup()!.style.left).toBe('308px')
    expect(popup()!.style.top).toBe('100px')
    rect.mockRestore()
  })

  it('has "Reset colours" by the switch only when a colour was changed', async () => {
    const { user } = await open()
    expect(reset()).not.toBeInTheDocument()

    await type(user, '#ff0000')
    // In the row of the switch.
    expect(reset()!.parentElement).toBe(switchRow())

    // The standard colour again is no change.
    await type(user, '#2563eb')
    expect(reset()).not.toBeInTheDocument()

    await type(user, '#ff0000')
    closedByBrowser()
    await user.click(screen.getByRole('checkbox', { name: 'Colour the parcels' }))
    await user.click(reset()!)
    expect(square()).toBe('rgb(37, 99, 235)')
    expect(reset()).not.toBeInTheDocument()
  })

  // jsdom has no layout: the fixed height is what keeps the list in its place.
  it('has room for "Reset colours" before it is there', async () => {
    const { user } = await open()
    const row = switchRow()
    expect(row).toHaveClass('h-10', 'pointer-coarse:h-11')
    const list = row.parentElement!.children.length

    await type(user, '#ff0000')

    expect(reset()!.parentElement).toBe(row)
    expect(row.parentElement!.children).toHaveLength(list)
  })

  it('gives the focus to the switch after "Reset colours"', async () => {
    const { user } = await open()
    await type(user, '#ff0000')
    closedByBrowser()

    await user.click(reset()!)

    expect(colourSwitch()).toHaveFocus()
    expect(colourSwitch()).toBeChecked()
  })

  it('keeps the numbers of all classes for another colour', async () => {
    const { user } = await open()
    const before = parcel().textContent

    await type(user, '#ff0000')

    expect(square()).toBe('rgb(255, 0, 0)')
    expect(parcel().textContent).toBe(before)
  })
})
