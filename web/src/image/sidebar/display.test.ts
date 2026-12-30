import { describe, expect, it } from 'vitest'
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import {
  aroundMiddle,
  automatic,
  firstColours,
  firstLight,
  queryOf,
  rangeOf,
  roundedLimit,
  sameChange,
  sameDraft,
  startBands,
  startColour,
  type Change,
  type Draft,
} from './display.ts'
import { firstRendering } from './rendering.ts'

const numbers: BandNumbers = {
  min: 3,
  max: 250,
  mean: 100,
  stddev: 20,
  low: 70,
  high: 180,
  codes: null,
}

describe('rangeOf', () => {
  it.each([
    ['percent', [70, 180]],
    ['minmax', [3, 250]],
    ['stddev', [60, 140]],
  ] as const)('gives the range of %s', (mode, range) => {
    expect(rangeOf(mode, numbers)).toEqual(range)
  })
})

describe('rangeOf rounds the automatic ranges', () => {
  const range = (low: number, high: number) => rangeOf('percent', { ...numbers, low, high })

  it.each([
    ['to a thousandth of the span', 201.12431056543, 743.1808970777499, [201.1, 743.2]],
    ['without a tail of the floating point', 0.1 + 0.2, 0.7000000000000001, [0.3, 0.7]],
    ['and keeps whole numbers whole', 80, 716, [80, 716]],
    ['but never more than to whole numbers', 3.2, 65535, [3, 65535]],
    ['also below zero', -12.3456789, -2.3456789, [-12.35, -2.35]],
    ['but not without a span', 7.123456789, 7.123456789, [7.123456789, 7.123456789]],
  ])('%s', (_, low, high, rounded) => {
    expect(range(low, high)).toEqual(rounded)
  })
})

describe('aroundMiddle', () => {
  it.each([
    ['the larger distance on both sides', [-40, 90], 0, [-90, 90]],
    ['also below the middle', [-90, 40], 0, [-90, 90]],
    ['a middle that is not 0', [6, 1500], 100, [-1300, 1500]],
    ['a middle outside the range', [80, 716], 0, [-716, 716]],
    ['without a tail of the floating point', [0.1, 0.2], 0.3, [0.1, 0.5]],
  ] as const)('gives %s', (_, range, middle, around) => {
    expect(aroundMiddle([...range], middle)).toEqual(around)
  })
})

describe('queryOf', () => {
  it('is empty for automatic', () => {
    expect(queryOf({ type: 'automatic' })).toBe('')
  })

  it('has one band of grey', () => {
    const query = queryOf({ type: 'grey', band: 4, range: 'fixed', ranges: [[-1.5, 3000]] })

    expect(query).toBe('type=grey&band=4&min=-1.5&max=3000')
  })

  it('has the three bands of colour and their ranges in the order red, green, blue', () => {
    const query = queryOf({
      type: 'rgb',
      bands: [4, 3, 2],
      range: 'percent',
      ranges: [
        [1, 2],
        [3, 4],
        [5, 5],
      ],
    })

    expect(query).toBe(
      'type=rgb&band=4&band=3&band=2&min=1&max=2&min=3&max=4&min=5&max=5',
    )
  })

  it('has the ramp after the range, and asks for classes', () => {
    const settings = { type: 'ramp', band: 2, range: 'fixed', ranges: [[0, 10]] } as const
    const smooth = queryOf({ ...settings, ranges: [[0, 10]], colours: firstColours })

    expect(smooth).toBe('type=ramp&band=2&min=0&max=10&ramp=viridis')

    const classes = queryOf({
      ...settings,
      ranges: [[0, 10]],
      colours: { ramp: 'RdBu', reverse: true, classes: 5, mode: 'quantile', middle: 0 },
    })

    expect(classes).toBe(
      'type=ramp&band=2&min=0&max=10&ramp=RdBu&reverse=1&classes=5&mode=quantile',
    )
  })

  // A "+" in an address means a space.
  it('keeps the plus of a very large number', () => {
    const query = queryOf({ type: 'grey', band: 1, range: 'fixed', ranges: [[0, 1e21]] })

    expect(new URLSearchParams(query).get('max')).toBe('1e+21')
  })
})

describe('startBands', () => {
  const image = (band_count: number, band_names: string[] = []) =>
    ({ band_count, band_names }) as ImageRecord

  it.each([
    ['the bands that the names give', image(4, ['Blue', ' green', 'RED', 'nir']), [3, 2, 1]],
    ['the first three without such names', image(4, ['a', 'b', 'c', 'd']), [1, 2, 3]],
    ['the first three without all three names', image(3, ['blue', 'green', '']), [1, 2, 3]],
    ['the last band again for two bands', image(2), [1, 2, 2]],
    ['the one band', image(1), [1, 1, 1]],
  ])('gives %s', (_, record, bands) => {
    expect(startBands(record)).toEqual(bands)
  })
})

describe('roundedLimit', () => {
  it.each([
    // Int16 0 to 8000 in 3 classes: 2667 is in the class above.
    ['down, not to the nearest', 8000 / 3, [0, 8000], 2666],
    ['down also below zero', -8000 / 3, [-8000, 0], -2667],
    ['a whole number as it is', 300, [0, 1000], 300],
    ['without a tail of the floating point', 0.29 * 100, [0, 100], 29],
    ['to a thousandth of the span', 5 / 3, [0, 5], 1.666],
  ] as const)('rounds %s', (_, limit, range, label) => {
    expect(roundedLimit(limit, [...range])).toBe(label)
  })
})

describe('startColour', () => {
  const colours = Array.from({ length: 256 }, (_, i) => startColour(i))

  it('starts with the colours of Dark2, then the same ones lighter', () => {
    expect(colours.slice(0, 8)).toEqual([
      '#1b9e77', '#d95f02', '#7570b3', '#e7298a', '#66a61e', '#e6ab02', '#a6761d', '#666666',
    ])
    const channels = (colour: string) => [1, 3, 5].map((at) => parseInt(colour.slice(at, at + 2), 16))
    colours.slice(8, 16).forEach((lighter, i) => {
      channels(lighter).forEach((value, c) => {
        expect(value).toBeGreaterThan(channels(colours[i])[c])
      })
    })
  })

  it('has 256 different colours, without white and the grey of "Other"', () => {
    expect(new Set(colours).size).toBe(256)
    for (const colour of colours) expect(colour).toMatch(/^#[0-9a-f]{6}$/)
    expect(colours).not.toContain('#ffffff')
    // internal/domain/lookup.go
    expect(colours).not.toContain('#cccccc')
  })

  it('has no colour that looks like the grey of "Other"', () => {
    for (const colour of colours) {
      const channels = [1, 3, 5].map((at) => parseInt(colour.slice(at, at + 2), 16))
      expect(Math.hypot(...channels.map((value) => value - 0xcc))).toBeGreaterThan(20)
    }
  })
})

describe('queryOf with a hillshade', () => {
  it('has the band and the light, and no range', () => {
    const light = { azimuth: 315, altitude: 45, z: 2.5 }

    expect(queryOf({ type: 'hillshade', band: 2, light })).toBe(
      'type=hillshade&band=2&azimuth=315&altitude=45&z=2.5',
    )
  })
})

describe('queryOf with codes', () => {
  it('has each code with its colour, without "#", and no range', () => {
    const query = queryOf({
      type: 'codes',
      band: 2,
      colors: [
        [-1, '#1b9e77'],
        [7, '#d95f02'],
      ],
      changed: {},
    })

    expect(query).toBe('type=codes&band=2&color=-1%3A1b9e77&color=7%3Ad95f02')
  })
})

describe('sameDraft', () => {
  const grey: Draft = { type: 'grey', bands: [1], range: 'percent', ranges: [null] }
  const fixed: Draft = { ...grey, range: 'fixed', ranges: [[2, 40]] }
  const colour: Draft = { ...grey, type: 'ramp', colours: firstColours }
  const codes: Draft = { type: 'codes', bands: [1], range: 'percent', ranges: [] }
  const hill: Draft = { type: 'hillshade', bands: [1], range: 'percent', ranges: [], light: firstLight }
  const ramp = (part: Partial<typeof firstColours>, more: Partial<Draft> = {}): Draft => ({
    ...colour,
    colours: { ...firstColours, ...part },
    ...more,
  })

  it.each<[string, Draft, Draft]>([
    ['automatic twice', automatic, { ...automatic }],
    ['2–98% with and without known numbers', grey, { ...grey, ranges: [[2, 500]] }],
    ['the same fixed numbers', fixed, { ...fixed, ranges: [[2, 40]] }],
    ['no changed colour, as none or as empty', codes, { ...codes, changed: {} }],
    [
      'the same colours in another order',
      { ...codes, changed: { [-2]: '#000000', [-1]: '#111111' } },
      { ...codes, changed: { [-1]: '#111111', [-2]: '#000000' } },
    ],
    // What the map does not use does not count.
    ['another method without classes', colour, ramp({ mode: 'quantile' })],
    ['another middle of a sequential ramp', colour, ramp({ middle: 5 })],
  ])('takes %s as the same display', (_, a, b) => {
    expect(sameDraft(a, b)).toBe(true)
    expect(sameDraft(b, a)).toBe(true)
  })

  it.each<[string, Draft, Draft]>([
    ['type', grey, automatic],
    ['band', grey, { ...grey, bands: [2] }],
    ['way to calculate the range', grey, { ...grey, range: 'minmax' }],
    ['number of a fixed range', fixed, { ...fixed, ranges: [[2, 41]] }],
    ['number of a fixed range that is not known', fixed, { ...fixed, ranges: [null] }],
    ['ramp', colour, ramp({ ramp: 'magma' })],
    ['direction of the ramp', colour, ramp({ reverse: true })],
    ['class count', colour, ramp({ classes: 5 })],
    ['method of the classes', ramp({ classes: 5 }), ramp({ classes: 5, mode: 'quantile' })],
    ['middle of a diverging ramp', ramp({ ramp: 'RdBu' }), ramp({ ramp: 'RdBu', middle: 5 })],
    ['code colour', codes, { ...codes, changed: { 5: '#123456' } }],
    ['light', hill, { ...hill, light: { ...firstLight, azimuth: 90 } }],
    ['exaggeration', hill, { ...hill, light: { ...firstLight, z: 2 } }],
  ])('sees another %s', (_, a, b) => {
    expect(sameDraft(a, b)).toBe(false)
    expect(sameDraft(b, a)).toBe(false)
  })
})

describe('sameChange', () => {
  const draft: Draft = { type: 'grey', bands: [1], range: 'percent', ranges: [null] }
  const change: Change = { draft, rendering: firstRendering }
  const chosen: Change = {
    draft,
    rendering: firstRendering,
    codeColours: { 1: { 5: '#123456', 2: '#000000' }, 2: { 1: '#111111' } },
    light: { ...firstLight, azimuth: 90 },
  }

  it.each<[string, Change, Change]>([
    ['the same rendering in another object', change, { ...change, rendering: { ...firstRendering } }],
    ['no colours and an empty list', change, { ...change, codeColours: {} }],
    ['no colours and a band without one', change, { ...change, codeColours: { 1: {} } }],
    ['no light and the first light', change, { ...change, light: { ...firstLight } }],
    [
      'the same colours in another order',
      chosen,
      { ...chosen, codeColours: { 2: { 1: '#111111' }, 1: { 2: '#000000', 5: '#123456' } } },
    ],
  ])('takes %s as the same change', (_, a, b) => {
    expect(sameChange(a, b)).toBe(true)
    expect(sameChange(b, a)).toBe(true)
  })

  it.each<[string, Change, Change]>([
    ['draft', change, { ...change, draft: { ...draft, bands: [2] } }],
    ['rendering', change, { ...change, rendering: { ...firstRendering, gamma: 1.1 } }],
    ['hidden code colour', change, { ...change, codeColours: { 1: { 5: '#123456' } } }],
    ['band of a colour', chosen, { ...chosen, codeColours: { 1: chosen.codeColours![1] } }],
    ['hidden light', change, { ...change, light: { ...firstLight, z: 2 } }],
  ])('sees another %s', (_, a, b) => {
    expect(sameChange(a, b)).toBe(false)
    expect(sameChange(b, a)).toBe(false)
  })
})
