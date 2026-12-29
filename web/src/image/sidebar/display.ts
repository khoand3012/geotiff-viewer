// The settings of the display of a layer. No React.
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import type { RampName } from './ramps.ts'

export type RangeMode = 'percent' | 'minmax' | 'stddev' | 'fixed'

export type Settings =
  | { type: 'automatic' }
  | { type: 'rgb'; bands: [number, number, number]; range: RangeMode; ranges: [number, number][] }
  | { type: 'grey'; band: number; range: RangeMode; ranges: [number, number][] }
  | { type: 'ramp'; band: number; range: RangeMode; ranges: [number, number][]; colours: Colours }

// How a colour ramp is drawn.
export interface Colours {
  ramp: RampName
  reverse: boolean
  classes: number // 0: smooth
  mode: 'equal' | 'quantile' // of the classes
  middle: number // only for a diverging ramp
}

export const firstColours: Colours = {
  ramp: 'viridis',
  reverse: false,
  classes: 0,
  mode: 'equal',
  middle: 0,
}

// A diverging ramp has its middle colour at a value that the user chooses.
export const isDiverging = (ramp: RampName) => ramp === 'RdBu' || ramp === 'BrBG'

// What the controls of the panel show. It can differ from what is on the map.
export interface Draft {
  type: Settings['type']
  bands: number[] // red, green and blue, or the one band
  range: RangeMode
  ranges: ([number, number] | null)[] // for each band; null: not known yet
  colours?: Colours // only for ramp
}

export const automatic: Draft = { type: 'automatic', bands: [], range: 'percent', ranges: [] }

export function draftOf(settings: Settings): Draft {
  if (settings.type === 'automatic') return automatic
  const bands = settings.type === 'rgb' ? settings.bands : [settings.band]
  const colours = settings.type === 'ramp' ? settings.colours : undefined
  return { type: settings.type, bands, range: settings.range, ranges: settings.ranges, colours }
}

// To about a thousandth of the span, but never more than to whole numbers, which
// stay exact.
function rounder(span: number): (value: number) => number {
  if (!(span > 0)) return (value) => value
  // Divided by a whole power of ten: a product with 0.1 gives 0.30000000000000004.
  const scale = 10 ** -Math.min(0, Math.floor(Math.log10(span)) - 3)
  return (value) => {
    const result = Math.round(value * scale) / scale
    return Number.isFinite(result) ? result : value
  }
}

// Both ends rounded: else they are too long to read in their fields. Rounded
// here, so that the field, the address and the legend have the same number.
function rounded(low: number, high: number): [number, number] {
  const round = rounder(high - low)
  return [round(low), round(high)]
}

// A limit between two classes, as the legend of this range shows it.
export function roundedLimit(limit: number, [low, high]: [number, number]): number {
  return rounder(high - low)(limit)
}

// The smallest range with this middle that has the given one.
export function aroundMiddle([low, high]: [number, number], middle: number): [number, number] {
  const distance = Math.max(Math.abs(middle - low), Math.abs(high - middle))
  // Without the tail of the floating point, as in 0.30000000000000004.
  const clean = (value: number) => Number(value.toPrecision(15))
  return [clean(middle - distance), clean(middle + distance)]
}

export function rangeOf(mode: Exclude<RangeMode, 'fixed'>, numbers: BandNumbers): [number, number] {
  const { min, max, mean, stddev, low, high } = numbers
  if (mode === 'percent') return rounded(low, high)
  if (mode === 'minmax') return rounded(min, max)
  return rounded(mean - 2 * stddev, mean + 2 * stddev)
}

// The range of one band of the draft. A fixed one is as it is.
export function rangeFor(draft: Draft, channel: number, numbers: BandNumbers): [number, number] {
  const { range, ranges, colours } = draft
  if (range === 'fixed') return ranges[channel] ?? rangeOf('percent', numbers)
  const ends = rangeOf(range, numbers)
  // A band with one value keeps it, so that it gets the middle colour.
  const diverging = colours && isDiverging(colours.ramp) && numbers.min < numbers.max
  return diverging ? aroundMiddle(ends, colours.middle) : ends
}

// The query of /display; '' for automatic.
export function queryOf(settings: Settings): string {
  if (settings.type === 'automatic') return ''
  const query = new URLSearchParams({ type: settings.type })
  const bands = settings.type === 'rgb' ? settings.bands : [settings.band]
  for (const band of bands) query.append('band', String(band))
  for (const [min, max] of settings.ranges) {
    query.append('min', String(min))
    query.append('max', String(max))
  }
  if (settings.type === 'ramp') {
    const { ramp, reverse, classes, mode } = settings.colours
    query.append('ramp', ramp)
    if (reverse) query.append('reverse', '1')
    if (classes) {
      query.append('classes', String(classes))
      query.append('mode', mode)
    }
  }
  return query.toString()
}

// The bands for red, green and blue that the panel starts with. Those of the
// automatic picture, as far as the page knows them: the server also looks at
// colour tags, which the page does not get.
export function startBands({ band_count, band_names }: ImageRecord): [number, number, number] {
  const names = band_names.map((name) => name.trim().toLowerCase())
  const named = ['red', 'green', 'blue'].map((colour) => names.indexOf(colour) + 1)
  if (band_count >= 3 && named.every((band) => band > 0)) return named as [number, number, number]
  return [1, Math.min(2, band_count), Math.min(3, band_count)]
}
