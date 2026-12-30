import '@testing-library/jest-dom/vitest'
import { act, cleanup, createEvent, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ImageRecord, NotPlacedReason, Placed } from '../../shared/api.ts'
import type { Layer, Layers } from './layers.ts'
import LayersTab from './LayersTab.tsx'
import { firstRendering } from './rendering.ts'

const emptyText = 'No layers. Add an image from the tab Images.'

function record(id: string, more: Partial<ImageRecord> = {}): ImageRecord {
  return {
    id,
    original_name: `${id}.tif`,
    uploaded_at: '2026-12-25T08:30:15.123456Z',
    file_size: 2_500_000,
    width: 480,
    height: 320,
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

const layer = (id: string, more: Partial<Layer> = {}): Layer => ({
  image: record(id),
  visible: true,
  placement: placed(),
  settings: { type: 'automatic' },
  rendering: firstRendering,
  display: null,
  numbers: {},
  pending: null,
  failure: null,
  ...more,
})

function fakeLayers(layers: Layer[]) {
  return {
    layers,
    add: vi.fn(),
    remove: vi.fn(),
    setVisible: vi.fn(),
    move: vi.fn(),
    applyDisplay: vi.fn(),
    resetDisplay: vi.fn(),
    requestNumbers: vi.fn(),
  }
}

const onZoom = vi.fn()

function show(...layers: Layer[]) {
  const fake = fakeLayers(layers)
  const user = userEvent.setup()
  const view = render(<LayersTab layers={fake} onZoom={onZoom} />)
  return { user, fake, view }
}

// The tab with layers that really move.
function Moving({ start }: { start: Layer[] }) {
  const [list, setList] = useState(start)
  const layers: Layers = {
    ...fakeLayers(list),
    move: (id, overId) =>
      setList((current) => {
        const next = [...current]
        const at = (wanted: string) => current.findIndex((l) => l.image.id === wanted)
        next.splice(at(overId), 0, ...next.splice(at(id), 1))
        return next
      }),
  }
  return <LayersTab layers={layers} onZoom={onZoom} />
}

// jsdom has no layout. A row is 40 high and starts at x 10. The menu is
// 200 by 80.
let rowRect: ((index: number) => DOMRect) | null
let menuSize: [number, number]

const rows = () => screen.getAllByRole('listitem')
const row = (name: string) => screen.getByText(name).closest('li')!
const names = () => rows().map((item) => within(item).getByRole('checkbox').getAttribute('aria-label'))
const handle = (name: string) => screen.getByRole('button', { name: `Move ${name}` })
const checkbox = (name: string) => screen.getByRole('checkbox', { name: `Show ${name}` })
const menu = () => screen.queryByRole('menu')
const menuItem = (name: string) => screen.getByRole('menuitem', { name })
const properties = () => screen.queryByRole('dialog')
// The sensors of dnd-kit start to listen after a timeout.
const tick = () => act(() => new Promise<void>((resolve) => setTimeout(resolve, 0)))

// A right-click in the middle of a row. false means that the browser's menu is
// prevented.
function rightClick(name: string, x = 50, y?: number) {
  const item = row(name)
  return fireEvent.contextMenu(item, {
    clientX: x,
    clientY: y ?? item.getBoundingClientRect().top + 20,
    button: 2,
  })
}

// Picks up a row with the keyboard, and presses a key during the drag.
async function grab(name: string) {
  handle(name).focus()
  fireEvent.keyDown(handle(name), { key: ' ', code: 'Space' })
  await tick()
}

async function press(name: string, key: string, code = key) {
  fireEvent.keyDown(handle(name), { key, code })
  await tick()
}

async function pickUpWithPointer(name: string) {
  fireEvent.pointerDown(handle(name), { isPrimary: true, button: 0, clientX: 20, clientY: 20 })
  await tick()
}

// The tab again, with other layers.
const change = (view: ReturnType<typeof show>['view'], ...layers: Layer[]) =>
  view.rerender(<LayersTab layers={fakeLayers(layers)} onZoom={onZoom} />)

function pressEscape(target: Element) {
  const event = createEvent.keyDown(target, { key: 'Escape', code: 'Escape' })
  fireEvent(target, event)
  return event
}

beforeEach(() => {
  onZoom.mockReset()
  rowRect = null
  menuSize = [200, 80]
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    if (this.getAttribute('role') === 'menu') return new DOMRect(0, 0, ...menuSize)
    const item = this.closest('li')
    if (!item) return new DOMRect()
    const index = [...item.parentElement!.children].indexOf(item)
    return rowRect ? rowRect(index) : new DOMRect(10, index * 40, 300, 40)
  })
  // jsdom's dialog cannot open or close.
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
    this.dispatchEvent(new Event('close'))
  }
})

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('the rows', () => {
  it('are in the order of the layers, with their controls', async () => {
    const { user, fake } = show(layer('b'), layer('a', { visible: false }))

    expect(names()).toEqual(['Show b.tif', 'Show a.tif'])
    expect(rows()[0]).toHaveTextContent('b.tif')
    expect(handle('b.tif')).toHaveClass('touch-none')
    expect(checkbox('b.tif')).toBeChecked()
    expect(checkbox('a.tif')).not.toBeChecked()

    await user.click(checkbox('b.tif'))
    expect(fake.setVisible).toHaveBeenLastCalledWith('b', false)
    await user.click(checkbox('a.tif'))
    expect(fake.setVisible).toHaveBeenLastCalledWith('a', true)
    await user.click(screen.getByRole('button', { name: 'Remove a.tif from the layers' }))
    expect(fake.remove).toHaveBeenCalledExactlyOnceWith('a')
  })

  it('mark a placed layer that has no real position', () => {
    show(layer('a', { placement: placed({ reason: 'no_crs' }) }), layer('b'))

    const mark = within(row('a.tif')).getByRole('img', { name: 'No CRS detected' })
    expect(mark).toHaveTextContent('?')
    expect(mark).toHaveAttribute('title', 'No CRS detected')
    expect(checkbox('a.tif')).toBeEnabled()
    expect(within(row('b.tif')).queryByRole('img')).not.toBeInTheDocument()
  })

  const badges: [NotPlacedReason, string][] = [
    ['not_convertible', 'CRS not supported'],
    ['outside_map', 'Outside the map area'],
    ['crosses_180', 'Crosses the 180° line'],
    ['no_position', 'No position in the file'],
  ]

  it.each([
    ...badges.map(([reason, text]) => [reason, { placed: false, reason } as const, text] as const),
    ['failed', 'failed', 'The map position could not be loaded.'] as const,
    ['not found', 'not found', 'Image not found'] as const,
    ['loading', 'loading', 'Loading…'] as const,
  ])('cannot switch on a layer that is not placed: %s', (_, placement, text) => {
    show(layer('a', { placement }))

    expect(checkbox('a.tif')).not.toBeChecked()
    expect(checkbox('a.tif')).toBeDisabled()
    expect(within(row('a.tif')).getByText(text)).toBeInTheDocument()
  })

  it('say so when there are none', () => {
    show()

    expect(screen.getByText(emptyText)).toBeInTheDocument()
    expect(screen.queryByRole('listitem')).not.toBeInTheDocument()
  })
})

describe('dragging with the keyboard', () => {
  it('moves a row down', async () => {
    render(<Moving start={[layer('a'), layer('b'), layer('c')]} />)

    await grab('a.tif')
    await press('a.tif', 'ArrowDown')
    await press('a.tif', ' ', 'Space')

    expect(names()).toEqual(['Show b.tif', 'Show a.tif', 'Show c.tif'])
  })

  it('calls move with the two layers', async () => {
    const { fake } = show(layer('a'), layer('b'))

    await grab('a.tif')
    await press('a.tif', 'ArrowDown')
    await press('a.tif', ' ', 'Space')

    expect(fake.move).toHaveBeenCalledExactlyOnceWith('a', 'b')
  })

  it('puts the row back with Escape, which does nothing else', async () => {
    const { fake } = show(layer('a'), layer('b'))

    await grab('a.tif')
    expect(handle('a.tif')).toHaveAttribute('aria-pressed', 'true')
    await press('a.tif', 'ArrowDown')
    const escape = pressEscape(handle('a.tif'))
    await tick()

    expect(escape.defaultPrevented).toBe(true)
    expect(handle('a.tif')).not.toHaveAttribute('aria-pressed')
    expect(fake.move).not.toHaveBeenCalled()
  })
})

describe('after a drag', () => {
  it('leaves Escape to the viewer, and opens the menu again', async () => {
    show(layer('a'), layer('b'))

    await grab('a.tif')
    await press('a.tif', 'ArrowDown')
    await press('a.tif', ' ', 'Space')

    expect(pressEscape(document.body).defaultPrevented).toBe(false)
    rightClick('a.tif')
    expect(menu()).toBeInTheDocument()
  })

  it('does the same when the last row is removed during a drag', async () => {
    const { view } = show(layer('a'))
    await grab('a.tif')

    change(view)
    await tick()

    expect(pressEscape(document.body).defaultPrevented).toBe(false)
  })

  it.each([
    ['keyboard', grab],
    ['pointer', pickUpWithPointer],
  ])('does the same when the row is removed during a %s drag', async (_, pickUp) => {
    const { view } = show(layer('a'), layer('b'))
    await pickUp('a.tif')

    change(view, layer('b'))
    await tick()

    expect(pressEscape(document.body).defaultPrevented).toBe(false)
    rightClick('b.tif')
    expect(menu()).toBeInTheDocument()
  })
})

describe('the messages for screen readers', () => {
  // The names differ from the ids, which must not be heard.
  const river = () => layer('7f3a', { image: record('7f3a', { original_name: 'river.tif' }) })
  const town = () => layer('9c1b', { image: record('9c1b', { original_name: 'town.tif' }) })

  // Every message of dnd-kit, in order.
  function listen() {
    const heard: string[] = []
    const observer = new MutationObserver(() => {
      const text = screen.queryByRole('status')?.textContent
      if (text && text !== heard.at(-1)) heard.push(text)
    })
    observer.observe(document.body, { subtree: true, childList: true, characterData: true })
    return heard
  }

  it('use the file name for a move', async () => {
    const heard = listen()
    show(river(), town())

    await grab('river.tif')
    await press('river.tif', 'ArrowDown')
    await press('river.tif', 'ArrowUp')
    await press('river.tif', 'ArrowDown')
    await press('river.tif', ' ', 'Space')

    expect(heard).toEqual([
      'Picked up river.tif.',
      'river.tif is at position 2 of 2.',
      // Back at its own place, the position is said again.
      'river.tif is at position 1 of 2.',
      'river.tif is at position 2 of 2.',
      'river.tif was dropped at position 2 of 2.',
    ])
  })

  it('use the file name for a move that is cancelled', async () => {
    const heard = listen()
    show(river(), town())

    await grab('river.tif')
    pressEscape(handle('river.tif'))
    await tick()

    expect(heard.at(-1)).toBe('Move cancelled. river.tif is back at its place.')
  })

  it('name no id when the layer is gone', async () => {
    const heard = listen()
    const { view } = show(river(), town())
    await grab('river.tif')

    change(view, town())
    await tick()
    pressEscape(document.body)
    await tick()

    expect(heard.length).toBeGreaterThan(0)
    expect(heard.join(' ')).not.toMatch(/7f3a|9c1b/)
  })
})

describe('dragging with the pointer', () => {
  it('stops with Escape, which does nothing else', async () => {
    const { fake } = show(layer('a'), layer('b'))

    fireEvent.pointerDown(handle('a.tif'), { isPrimary: true, button: 0, clientX: 20, clientY: 20 })
    await tick()
    expect(handle('a.tif')).toHaveAttribute('aria-pressed', 'true')
    // A long press on the handle also asks for a menu.
    expect(rightClick('a.tif')).toBe(false)
    expect(menu()).not.toBeInTheDocument()
    const escape = pressEscape(document.body)
    await tick()

    expect(escape.defaultPrevented).toBe(true)
    expect(handle('a.tif')).not.toHaveAttribute('aria-pressed')
    expect(fake.move).not.toHaveBeenCalled()
    // Without a drag, Escape is left to the viewer.
    expect(pressEscape(document.body).defaultPrevented).toBe(false)
  })
})

describe('the menu of a row', () => {
  it('replaces the menu of the browser, with the focus on the first entry', () => {
    show(layer('a'))

    expect(rightClick('a.tif')).toBe(false)

    expect(within(menu()!).getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Zoom to layer',
      'Display',
      'Properties',
    ])
    expect(menuItem('Zoom to layer')).toHaveFocus()
    expect(menu()).toHaveStyle({ left: '50px', top: '20px' })
    // It is inside the viewer's dialog: nothing outside can be used.
    expect(screen.getByRole('list').parentElement!.parentElement).toContainElement(menu())
  })

  it('opens at the row with the keyboard', () => {
    show(layer('a'), layer('b'))

    fireEvent.contextMenu(row('b.tif'), { clientX: 0, clientY: 0 })

    expect(menu()).toHaveStyle({ left: '10px', top: '80px' })
    expect(menuItem('Zoom to layer')).toHaveFocus()
  })

  it('stays inside the window', () => {
    rowRect = () => new DOMRect(0, 0, 1024, 768)
    show(layer('a'))

    rightClick('a.tif', 1000, 750)

    expect(window.innerWidth).toBe(1024)
    expect(window.innerHeight).toBe(768)
    expect(menu()).toHaveStyle({ left: '824px', top: '688px' })
  })

  it('starts at the edge when it is larger than the window', () => {
    menuSize = [2000, 1000]
    show(layer('a'))

    rightClick('a.tif')

    expect(menu()).toHaveStyle({ left: '0px', top: '0px' })
  })

  it('keeps the focus on a press on its edge', () => {
    show(layer('a'))
    rightClick('a.tif')

    expect(fireEvent.mouseDown(menu()!)).toBe(false)
  })

  it('does not come back with a layer that was gone', () => {
    const { view } = show(layer('a'))
    rightClick('a.tif')

    change(view)
    change(view, layer('a'))

    expect(menu()).not.toBeInTheDocument()
  })

  it('moves with the arrow keys', async () => {
    const { user } = show(layer('a'))
    rightClick('a.tif')

    await user.keyboard('{ArrowDown}')
    expect(menuItem('Display')).toHaveFocus()
    await user.keyboard('{ArrowDown}')
    expect(menuItem('Properties')).toHaveFocus()
    await user.keyboard('{ArrowDown}')
    expect(menuItem('Zoom to layer')).toHaveFocus()
    await user.keyboard('{ArrowUp}')
    expect(menuItem('Properties')).toHaveFocus()
  })

  it('closes with Escape, which does nothing else', () => {
    show(layer('a'))
    rightClick('a.tif')

    const escape = pressEscape(menuItem('Zoom to layer'))

    expect(escape.defaultPrevented).toBe(true)
    expect(menu()).not.toBeInTheDocument()
    expect(row('a.tif')).toHaveFocus()
  })

  it('closes when the focus leaves it with Tab', async () => {
    const { user } = show(layer('a'))
    rightClick('a.tif')

    await user.tab()

    expect(menu()).not.toBeInTheDocument()
  })

  it('closes with a press outside, not with a press inside', () => {
    show(layer('a'))
    rightClick('a.tif')

    fireEvent.pointerDown(menuItem('Properties'))
    expect(menu()).toBeInTheDocument()

    fireEvent.pointerDown(document.body)
    expect(menu()).not.toBeInTheDocument()
    // The press chooses where the focus goes.
    expect(row('a.tif')).not.toHaveFocus()
  })

  it('closes with a scroll', () => {
    show(layer('a'))
    rightClick('a.tif')

    fireEvent.scroll(screen.getByRole('list'))

    expect(menu()).not.toBeInTheDocument()
    expect(row('a.tif')).toHaveFocus()
  })

  it.each([true, false])('zooms to a layer, visible: %s', async (visible) => {
    const { user } = show(layer('a', { visible }))
    rightClick('a.tif')

    await user.click(menuItem('Zoom to layer'))

    expect(onZoom).toHaveBeenCalledExactlyOnceWith('a')
    expect(menu()).not.toBeInTheDocument()
    expect(row('a.tif')).toHaveFocus()
  })

  it('cannot zoom to a layer that is not placed', async () => {
    const { user } = show(layer('a', { placement: { placed: false, reason: 'outside_map' } }))
    rightClick('a.tif')

    expect(menuItem('Zoom to layer')).toHaveAttribute('aria-disabled', 'true')
    expect(menuItem('Zoom to layer')).toHaveFocus()
    await user.click(menuItem('Zoom to layer'))

    expect(onZoom).not.toHaveBeenCalled()
    expect(menu()).toBeInTheDocument()
  })
})

describe('a double-click on a row', () => {
  it('zooms to the layer, also when it is hidden', async () => {
    const { user } = show(layer('a'), layer('b', { visible: false }))

    await user.dblClick(screen.getByText('a.tif'))
    await user.dblClick(row('b.tif'))

    expect(onZoom.mock.calls).toEqual([['a'], ['b']])
  })

  it('does not zoom from the controls of the row', async () => {
    const { user } = show(layer('a'))

    await user.dblClick(checkbox('a.tif'))
    await user.dblClick(handle('a.tif'))
    await user.dblClick(screen.getByRole('button', { name: 'Remove a.tif from the layers' }))

    expect(onZoom).not.toHaveBeenCalled()
  })

  it('does nothing for a layer that is not placed', async () => {
    const { user } = show(layer('a', { placement: 'loading' }))

    await user.dblClick(screen.getByText('a.tif'))

    expect(onZoom).not.toHaveBeenCalled()
  })
})

describe('the properties of a layer', () => {
  async function open(one: Layer) {
    const shown = show(one)
    rightClick(one.image.original_name)
    await shown.user.click(menuItem('Properties'))
    return shown
  }

  const term = (name: string) =>
    within(properties()!).getByText(name, { selector: 'dt' }).nextElementSibling

  it('are in a window with the name of the image', async () => {
    const image = record('a', {
      band_count: 2,
      band_names: ['red', ''],
      nodata: '0',
      crs: 'EPSG:4326',
      pixel_size: [10, 20],
    })
    await open(layer('a', { image }))

    expect(menu()).not.toBeInTheDocument()
    expect(screen.getByRole('dialog', { name: 'a.tif' })).toHaveAttribute('open')
    expect([...properties()!.querySelectorAll('dt')].map((dt) => dt.textContent)).toEqual([
      'Name',
      'Uploaded',
      'File size',
      'Size',
      'Bands',
      'Data type',
      'NoData',
      'CRS',
      'Pixel size',
      'Position',
    ])
    expect(term('Name')).toHaveTextContent('a.tif')
    expect(term('Uploaded')).toHaveTextContent(new Date(image.uploaded_at).toLocaleString())
    expect(term('File size')).toHaveTextContent('2.5 MB')
    expect(term('Size')).toHaveTextContent('480 × 320 pixels')
    expect(term('Bands')).toHaveTextContent('2 bands (red, unnamed)')
    expect(term('Data type')).toHaveTextContent('UInt16')
    expect(term('NoData')).toHaveTextContent('0')
    // As in the header: the CRS of the placement comes first.
    expect(term('CRS')).toHaveTextContent('EPSG:32651')
    expect(term('Pixel size')).toHaveTextContent('10 × 20 (CRS units)')
    expect(term('Position')).toHaveTextContent('From the file')
  })

  it('say what is not known', async () => {
    await open(layer('a', { placement: placed({ crs: null }) }))

    expect(term('NoData')).toHaveTextContent('Not declared')
    expect(term('CRS')).toHaveTextContent('No CRS')
    expect(term('Pixel size')).toHaveTextContent('Not known')
  })

  it('have all notes about the position', async () => {
    await open(
      layer('a', {
        placement: placed({ reason: 'local_crs', source: 'control_points', approximate: true }),
      }),
    )

    expect([...term('Position')!.children].map((note) => note.textContent)).toEqual([
      'Local coordinate system',
      'Position from control points',
      'Approximate position',
    ])
  })

  it('say why a layer is not placed', async () => {
    const image = record('a', { crs: 'EPSG:4326' })
    await open(layer('a', { image, placement: { placed: false, reason: 'outside_map' } }))

    expect(term('Position')).toHaveTextContent('Outside the map area')
    expect(term('CRS')).toHaveTextContent('EPSG:4326')
  })

  it('open with the focus on the row, where the browser gives it back', async () => {
    await open(layer('a'))

    // The name is in the window too.
    expect(rows()[0]).toHaveFocus()
  })

  it('do not come back with a layer that was gone', async () => {
    const { view } = await open(layer('a'))

    change(view)
    change(view, layer('a'))

    expect(properties()).not.toBeInTheDocument()
  })

  it('close with their button', async () => {
    const { user } = await open(layer('a'))

    await user.click(within(properties()!).getByRole('button', { name: 'Close' }))

    expect(properties()).not.toBeInTheDocument()
  })

  it('keep their close and cancel events from the viewer', () => {
    const closed = vi.fn()
    const cancelled = vi.fn()
    render(
      <dialog open onClose={closed} onCancel={cancelled} aria-label="viewer">
        <LayersTab layers={fakeLayers([layer('a')])} onZoom={onZoom} />
      </dialog>,
    )
    rightClick('a.tif')
    fireEvent.click(menuItem('Properties'))
    const inner = screen.getByRole<HTMLDialogElement>('dialog', { name: 'a.tif' })

    // What Escape does in the browser.
    fireEvent(inner, new Event('cancel', { cancelable: true }))
    act(() => inner.close())

    expect(closed).not.toHaveBeenCalled()
    expect(cancelled).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog', { name: 'a.tif' })).not.toBeInTheDocument()
    expect(screen.getByRole('dialog', { name: 'viewer' })).toContainElement(row('a.tif'))
  })
})

describe('the panel "Display"', () => {
  const button = () => screen.getByRole('button', { name: 'Display of river.tif' })
  const panel = () => screen.queryByRole('group', { name: 'Display of river.tif' })
  const back = () => screen.getByRole('button', { name: 'Back to the layers' })
  const list = () => screen.queryByRole('list')

  it('opens from the button of the row, in place of the list', async () => {
    const { user } = show(layer('river'))

    await user.hover(button())
    expect(document.querySelector('[data-tooltip]')).toHaveTextContent('Display')
    await user.click(button())

    expect(panel()).toBeInTheDocument()
    expect(list()).not.toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Type' })).toHaveFocus()

    await user.click(back())
    expect(panel()).not.toBeInTheDocument()
    expect(list()).toBeInTheDocument()
    expect(button()).toHaveFocus()
  })

  it('works with the keyboard, and Escape goes back without closing the viewer', async () => {
    const { user } = show(layer('river'))
    button().focus()
    await user.keyboard('{Enter}')

    const escape = pressEscape(screen.getByRole('combobox', { name: 'Type' }))

    expect(escape.defaultPrevented).toBe(true)
    expect(panel()).not.toBeInTheDocument()
    expect(button()).toHaveFocus()
    // Without the panel, Escape is the viewer's again.
    expect(pressEscape(button()).defaultPrevented).toBe(false)
  })

  it('takes Escape also when the focus has left it', async () => {
    const { user } = show(layer('river'))
    await user.click(button())

    expect(pressEscape(document.body).defaultPrevented).toBe(true)
    expect(panel()).not.toBeInTheDocument()
  })

  it('leaves Escape alone while its tab is hidden', async () => {
    const { user, view, fake } = show(layer('river'))
    await user.click(button())

    view.rerender(<LayersTab layers={fake} onZoom={onZoom} hidden />)

    expect(pressEscape(document.body).defaultPrevented).toBe(false)
    expect(panel()).toBeInTheDocument()
  })

  it('cannot be opened for a layer that is not on the map', () => {
    show(layer('river', { placement: { placed: false, reason: 'outside_map' } }))

    expect(button()).toBeDisabled()
    rightClick('river.tif')
    expect(menuItem('Display')).toHaveAttribute('aria-disabled', 'true')
    fireEvent.click(menuItem('Display'))
    expect(panel()).not.toBeInTheDocument()
  })

  it('opens from the menu, and gives the focus back to the row', async () => {
    const { user } = show(layer('river'))
    rightClick('river.tif')

    await user.click(menuItem('Display'))

    expect(menu()).not.toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Type' })).toHaveFocus()
    await user.click(back())
    expect(row('river.tif')).toHaveFocus()
  })

  it('closes when its layer is removed, and does not come back with it', async () => {
    const { user, view } = show(layer('river'))
    await user.click(button())

    change(view)
    expect(panel()).not.toBeInTheDocument()
    change(view, layer('river'))

    expect(panel()).not.toBeInTheDocument()
    expect(list()).toBeInTheDocument()
  })

  it('has the legend of a layer in its row', () => {
    const entries = [
      { value: 2, color: '#000000' },
      { value: 500, color: '#ffffff' },
    ]
    show(
      layer('river', {
        settings: { type: 'grey', band: 1, range: 'percent', ranges: [[2, 500]] },
        display: { tiles: '', legend: { kind: 'ramp', entries } },
      }),
      layer('b'),
    )

    expect(within(row('river.tif')).getByRole('group')).toHaveAccessibleName('Legend of river.tif')
    expect(within(row('b.tif')).queryByRole('group')).not.toBeInTheDocument()
  })

  it('shows below the name why the display of a layer could not be made', () => {
    const failure = 'This display could not be made. Please try again.'
    show(layer('river', { failure }), layer('b'))

    expect(within(row('river.tif')).getByRole('alert')).toHaveTextContent(failure)
    expect(within(row('b.tif')).queryByRole('alert')).not.toBeInTheDocument()
  })

  // jsdom can give the focus to a hidden element; a browser cannot.
  it('shows the list before the focus goes back to it', async () => {
    const { user } = show(layer('river'))
    await user.click(button())
    const hidden: boolean[] = []
    const opener = screen.getByRole('button', { name: 'Display of river.tif', hidden: true })
    opener.addEventListener('focus', () => hidden.push(opener.closest('[hidden]') !== null))

    pressEscape(screen.getByRole('combobox', { name: 'Type' }))

    expect(hidden).toEqual([false])
  })

  it('changes the display of its own layer', async () => {
    const { user, fake } = show(layer('b'), layer('river'))
    await user.click(button())

    fireEvent.change(screen.getByRole('combobox', { name: 'Type' }), {
      target: { value: 'hillshade' },
    })
    expect(fake.applyDisplay).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Apply' }))

    expect(fake.applyDisplay).toHaveBeenCalledExactlyOnceWith(
      'river',
      expect.objectContaining({ draft: expect.objectContaining({ type: 'hillshade' }) }),
    )

    // Nothing is on the map yet, so there is no question.
    await user.click(screen.getByRole('button', { name: 'Reset' }))
    expect(fake.resetDisplay).toHaveBeenCalledExactlyOnceWith('river')
  })
})

