import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { saveImage } from '../../shared/saveImage.ts'
import { useDownloads } from '../../shared/useDownloads.ts'
import type { Images } from '../../shared/useImages.ts'
import type { Layers } from './layers.ts'
import type { Parcels } from './parcels.ts'
import { firstRendering } from './rendering.ts'
import Sidebar, { type Tab } from './Sidebar.tsx'

vi.mock('../../shared/saveImage.ts', () => ({ saveImage: vi.fn() }))

afterEach(cleanup)

const noLayersText = 'No layers. Add an image from the tab Images.'

const layers: Layers = {
  layers: [],
  add: vi.fn(),
  remove: vi.fn(),
  setVisible: vi.fn(),
  move: vi.fn(),
  applyDisplay: vi.fn(),
  resetDisplay: vi.fn(),
  requestNumbers: vi.fn(),
}

const images: Images = {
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
}

const parcels: Parcels = {
  shapes: [],
  results: {},
  chosen: null,
  bands: null,
  bandsOf: () => undefined,
  waiting: false,
  failed: false,
  reasonOf: () => null,
  open: vi.fn(),
  add: vi.fn(),
  remove: vi.fn(),
  choose: vi.fn(),
  pickBand: vi.fn(),
  useBands: vi.fn(),
  retryBands: vi.fn(),
  retry: vi.fn(),
  toggle: vi.fn(),
}
const ndvi = {
  parcels,
  mapReady: true,
  drawing: false,
  onDraw: vi.fn(),
  onCancelDrawing: vi.fn(),
  onZoomParcel: vi.fn(),
  colours: { on: true, opacity: 70 },
  onColours: vi.fn(),
  classColours: {},
  onClassColours: vi.fn(),
}

const onTab = vi.fn()

// With the chosen tab and the collapsed state held outside, as the viewer does.
function Holder({ start, list = images }: { start: Tab; list?: Images }) {
  const [tab, setTab] = useState(start)
  const [collapsed, setCollapsed] = useState(false)
  return (
    <Sidebar
      collapsed={collapsed}
      onCollapsed={setCollapsed}
      tab={tab}
      onTab={(next) => {
        onTab(next)
        setTab(next)
      }}
      images={list}
      layers={layers}
      onZoom={vi.fn()}
      onAdd={vi.fn()}
      onFiles={vi.fn()}
      onRemoved={vi.fn()}
      ndvi={ndvi}
    />
  )
}

function show(start: Tab = 'layers') {
  onTab.mockClear()
  const user = userEvent.setup()
  render(<Holder start={start} />)
  return user
}

const tab = (name: 'Layers' | 'Images' | 'NDVI') => screen.getByRole('tab', { name })
const panel = () => screen.getByRole('tabpanel')

describe('the tabs', () => {
  it.each([
    ['layers', 'Layers', 'Images'],
    ['images', 'Images', 'Layers'],
  ] as const)('shows the given tab %s', (start, shown, other) => {
    show(start)

    expect(screen.getByRole('tablist')).toContainElement(tab(shown))
    expect(tab(shown)).toHaveAttribute('aria-selected', 'true')
    expect(tab(other)).toHaveAttribute('aria-selected', 'false')
    // Only the chosen tab is in the order of the Tab key.
    expect(tab(shown)).toHaveAttribute('tabindex', '0')
    expect(tab(other)).toHaveAttribute('tabindex', '-1')
    expect(panel()).toHaveAccessibleName(shown)
    expect(tab(shown)).toHaveAttribute('aria-controls', panel().id)
  })

  it('changes with a click', async () => {
    const user = show()
    expect(panel()).toHaveTextContent(noLayersText)

    await user.click(tab('Images'))

    expect(onTab).toHaveBeenLastCalledWith('images')
    expect(panel()).toHaveTextContent('Upload a GeoTIFF')
    await user.click(tab('Layers'))
    expect(onTab).toHaveBeenLastCalledWith('layers')
  })

  it('changes with the arrow keys, and the focus follows', async () => {
    const user = show()
    tab('Layers').focus()

    for (const [key, name] of [
      ['{ArrowRight}', 'Images'],
      ['{ArrowRight}', 'NDVI'],
      ['{ArrowRight}', 'Layers'],
      ['{ArrowLeft}', 'NDVI'],
      ['{ArrowLeft}', 'Images'],
      ['{ArrowLeft}', 'Layers'],
    ] as const) {
      await user.keyboard(key)
      expect(onTab).toHaveBeenLastCalledWith(name.toLowerCase())
      expect(tab(name)).toHaveFocus()
      expect(tab(name)).toHaveAttribute('aria-selected', 'true')
    }
  })

  it('has three tabs, and keeps the panels of the other ones', async () => {
    const user = show()
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual([
      'Layers',
      'Images',
      'NDVI',
    ])
    const layersText = screen.getByText(noLayersText)

    await user.click(tab('NDVI'))

    expect(onTab).toHaveBeenLastCalledWith('ndvi')
    expect(panel()).toHaveAccessibleName('NDVI')
    expect(panel()).toHaveTextContent('Draw a parcel to see its NDVI.')
    const ndviText = screen.getByText('Draw a parcel to see its NDVI.')
    await user.click(tab('Layers'))
    expect(layersText).toBeVisible()
    expect(ndviText).toBeInTheDocument()
    expect(ndviText).not.toBeVisible()
  })

  // A drag in the tab Layers and a running download must not be lost.
  it('keeps both tabs when another one is shown', async () => {
    const user = show()
    const text = screen.getByText(noLayersText)

    await user.click(tab('Images'))

    expect(text).toBeInTheDocument()
    expect(text).not.toBeVisible()
  })

  it('keeps a running download over a change of tab', async () => {
    let end!: (result: 'failed') => void
    vi.mocked(saveImage).mockReturnValueOnce(new Promise((resolve) => (end = resolve)))
    const image = { id: 'abc', original_name: 'abc.tif' } as Images['images'][number]
    onTab.mockClear()
    const user = userEvent.setup()
    // With the real downloads, so that the test checks the whole way.
    function Downloading() {
      const { downloads, download } = useDownloads()
      return <Holder start="images" list={{ ...images, images: [image], downloads, download }} />
    }
    render(<Downloading />)
    const download = () => screen.getByRole('button', { name: 'Download abc.tif' })
    await user.click(download())
    const button = download()

    await user.click(tab('Layers'))
    await user.click(tab('Images'))

    expect(download()).toBe(button)
    expect(button).toHaveAttribute('aria-busy', 'true')
    await act(async () => end('failed'))
    expect(screen.getByRole('alert')).toHaveTextContent(
      'abc.tif could not be downloaded. Please try again.',
    )
  })

  // Alt with the left arrow is "back" in the browser.
  it.each(['altKey', 'ctrlKey', 'metaKey'])('leaves an arrow key with %s alone', (modifier) => {
    show()

    for (const key of ['ArrowLeft', 'ArrowRight']) {
      // false would say that the browser's own action was stopped.
      expect(fireEvent.keyDown(tab('Layers'), { key, [modifier]: true })).toBe(true)
    }
    expect(onTab).not.toHaveBeenCalled()
  })
})

describe('collapsing', () => {
  it('hides and shows the sidebar, and the chosen tab stays', async () => {
    const user = show('images')
    const upload = screen.getByRole('button', { name: 'Upload a GeoTIFF' })

    await user.click(screen.getByRole('button', { name: 'Hide the sidebar' }))

    expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
    expect(screen.queryByRole('tabpanel')).not.toBeInTheDocument()
    expect(upload).toBeInTheDocument()
    expect(upload).not.toBeVisible()
    const opener = screen.getByRole('button', { name: 'Show the sidebar' })
    expect(opener).toHaveFocus()

    await user.click(opener)

    expect(tab('Images')).toHaveAttribute('aria-selected', 'true')
    expect(upload).toBeVisible()
    expect(onTab).not.toHaveBeenCalled()
  })
})

describe('what is open over the tab Layers', () => {
  const image = {
    id: 'abc',
    original_name: 'abc.tif',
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
  const one: Layers = {
    ...layers,
    layers: [
      {
        image,
        visible: true,
        placement: 'loading',
        settings: { type: 'automatic' },
        rendering: firstRendering,
        display: null,
        numbers: {},
        pending: null,
        failure: null,
      },
    ],
  }

  const sidebar = (tab: Tab, collapsed: boolean, onCollapsed: (collapsed: boolean) => void) => (
    <Sidebar
      tab={tab}
      onTab={onTab}
      collapsed={collapsed}
      onCollapsed={onCollapsed}
      images={images}
      layers={one}
      onZoom={vi.fn()}
      onAdd={vi.fn()}
      onFiles={vi.fn()}
      onRemoved={vi.fn()}
      ndvi={ndvi}
    />
  )
  // With the collapsed state held outside, as the viewer does.
  function Bar({ tab }: { tab: Tab }) {
    const [collapsed, setCollapsed] = useState(false)
    return sidebar(tab, collapsed, setCollapsed)
  }
  const bar = (tab: Tab) => <Bar tab={tab} />
  const collapse = () => fireEvent.click(screen.getByRole('button', { name: 'Hide the sidebar' }))
  const openMenu = () => fireEvent.contextMenu(screen.getByRole('listitem'))

  beforeEach(() => {
    // jsdom's dialog cannot open.
    HTMLDialogElement.prototype.showModal = function () {
      this.open = true
    }
  })

  // A hidden dialog that is still modal would block the whole page.
  it.each(['another tab', 'collapsing'])('closes with %s, and stays closed', (how) => {
    for (const properties of [false, true]) {
      const view = render(bar('layers'))
      openMenu()
      if (properties) fireEvent.click(screen.getByRole('menuitem', { name: 'Properties' }))
      expect(document.querySelector(properties ? 'dialog' : '[role="menu"]')).not.toBeNull()

      if (how === 'collapsing') collapse()
      else view.rerender(bar('images'))

      expect(document.querySelector('dialog, [role="menu"]')).toBeNull()
      if (how === 'collapsing') {
        fireEvent.click(screen.getByRole('button', { name: 'Show the sidebar' }))
      } else {
        view.rerender(bar('layers'))
      }
      expect(document.querySelector('dialog, [role="menu"]')).toBeNull()
      view.unmount()
    }
  })

  it('is open or closed as the viewer says', () => {
    const onCollapsed = vi.fn()
    const view = render(sidebar('images', false, onCollapsed))

    collapse()

    expect(onCollapsed).toHaveBeenLastCalledWith(true)
    expect(screen.getByRole('tablist')).toBeInTheDocument()
    view.rerender(sidebar('images', true, onCollapsed))
    expect(screen.queryByRole('tablist')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Show the sidebar' }))
    expect(onCollapsed).toHaveBeenLastCalledWith(false)
    view.rerender(sidebar('images', false, onCollapsed))
    expect(screen.getByRole('tablist')).toBeInTheDocument()
  })
})
