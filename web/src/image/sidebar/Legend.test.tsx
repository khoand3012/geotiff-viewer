import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import type { Legend as ServerLegend } from '../../shared/api.ts'
import { firstColours, type Settings } from './display.ts'
import type { Layer } from './layers.ts'
import Legend from './Legend.tsx'
import { firstRendering } from './rendering.ts'

afterEach(cleanup)

const ramp = (range: [number, number]): Settings => ({
  type: 'ramp',
  band: 2,
  range: 'fixed',
  ranges: [range],
  colours: firstColours,
})

const layer = (settings: Settings, legend: ServerLegend | null, names: string[] = []): Layer => ({
  image: {
    id: 'abc',
    original_name: 'dem.tif',
    uploaded_at: '2026-12-25T08:30:15Z',
    file_size: 1000,
    width: 480,
    height: 320,
    band_count: 2,
    band_names: names,
    data_type: 'Float32',
    nodata: null,
    crs: null,
    pixel_size: null,
    bands_assumed: false,
  },
  visible: true,
  placement: 'loading',
  settings,
  rendering: firstRendering,
  display: legend && { tiles: '', legend },
  numbers: {},
  pending: null,
  failure: null,
})

const legend = () => screen.getByRole('group', { name: 'Legend of dem.tif' })

describe('Legend', () => {
  it('shows a ramp with its lowest and highest value, and the name of the band', () => {
    const entries = [
      { value: 80.02, color: '#440154' },
      { value: 398, color: '#21918c' },
      { value: 716, color: '#fde725' },
    ]
    render(<Legend layer={layer(ramp([80.02, 716]), { kind: 'ramp', entries }, ['', 'elevation'])} />)

    expect(legend()).toHaveTextContent('elevation')
    // The same numbers as in the panel.
    expect(legend()).toHaveTextContent('Lowest value: 80.02')
    expect(legend()).toHaveTextContent('Highest value: 716')
    expect(legend()).not.toHaveTextContent('398')
    const strip = within(legend()).getByTestId('strip')
    expect(strip).toHaveAttribute('aria-hidden', 'true')
    // jsdom writes the colours as rgb().
    expect(strip.style.backgroundImage).toMatch(/rgb\(68, 1, 84\).*rgb\(33, 145, 140\).*rgb\(253, 231, 37\)/)
  })

  it('shows one colour and its value for a band with one value', () => {
    const entries = [{ value: 7, color: '#21918c' }]
    render(<Legend layer={layer(ramp([7, 7]), { kind: 'ramp', entries })} />)

    expect(legend()).toHaveTextContent(/^7$/)
    expect(within(legend()).queryByTestId('strip')).not.toBeInTheDocument()
  })

  it('shows the limits of classes, rounded as the ranges are', () => {
    const entries = [
      { value: 300, color: '#440154' },
      { value: 500.1234567, color: '#21918c' },
      { value: null, color: '#fde725' },
    ]
    render(<Legend layer={layer(ramp([0, 1000]), { kind: 'classes', entries })} />)

    const items = within(legend()).getAllByRole('listitem')
    expect(items.map((item) => item.textContent)).toEqual(['≤ 300', '300 – 500', '> 500'])
  })

  it('rounds a limit down, so that the label is not above it', () => {
    const entries = [
      { value: 8000 / 3, color: '#440154' },
      { value: 16000 / 3, color: '#21918c' },
      { value: null, color: '#fde725' },
    ]
    render(<Legend layer={layer(ramp([0, 8000]), { kind: 'classes', entries })} />)

    const items = within(legend()).getAllByRole('listitem')
    expect(items.map((item) => item.textContent)).toEqual(['≤ 2666', '2666 – 5333', '> 5333'])
  })

  it('shows each code and "Other", in a list that scrolls', () => {
    const entries = [
      { value: -1, color: '#1b9e77' },
      { value: 7, color: '#d95f02' },
      { value: null, color: '#cccccc' },
    ]
    const codes: Settings = { type: 'codes', band: 1, colors: [], changed: {} }
    render(<Legend layer={layer(codes, { kind: 'codes', entries }, ['cover'])} />)

    expect(legend()).toHaveTextContent('cover')
    const items = within(legend()).getAllByRole('listitem')
    expect(items.map((item) => item.textContent)).toEqual(['-1', '7', 'Other'])
    expect(within(legend()).getByRole('list')).toHaveClass('max-h-48', 'overflow-y-auto')
    // The hidden texts are absolute: without a positioned parent they make the
    // whole page scroll. jsdom has no layout, so only the classes are checked.
    expect(within(legend()).getByRole('list')).toHaveClass('relative')
    expect(legend()).toHaveClass('relative')
  })

  it('shows grey', () => {
    const entries = [
      { value: 2, color: '#000000' },
      { value: 500, color: '#ffffff' },
    ]
    const grey: Settings = { type: 'grey', band: 1, range: 'percent', ranges: [[2, 500]] }
    render(<Legend layer={layer(grey, { kind: 'ramp', entries })} />)

    expect(legend()).toHaveTextContent('Lowest value: 2')
    expect(legend()).toHaveTextContent('Highest value: 500')
  })

  it.each([
    ['Automatic', { type: 'automatic' } as Settings],
    [
      'Colour',
      { type: 'rgb', bands: [1, 2, 2], range: 'percent', ranges: [] } as unknown as Settings,
    ],
  ])('shows none for %s', (_, settings) => {
    const { container } = render(<Legend layer={layer(settings, null)} />)

    expect(container).toBeEmptyDOMElement()
  })
})
