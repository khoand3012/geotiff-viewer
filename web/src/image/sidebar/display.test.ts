import { describe, expect, it } from 'vitest'
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import { queryOf, rangeOf, startBands } from './display.ts'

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
    ['also to tens for a wide span', 3.2, 65535, [0, 65540]],
    ['also below zero', -12.3456789, -2.3456789, [-12.35, -2.35]],
    ['but not without a span', 7.123456789, 7.123456789, [7.123456789, 7.123456789]],
  ])('%s', (_, low, high, rounded) => {
    expect(range(low, high)).toEqual(rounded)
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
