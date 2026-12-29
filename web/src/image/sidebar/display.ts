// The settings of the display of a layer. No React.
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'

export type RangeMode = 'percent' | 'minmax' | 'stddev' | 'fixed'

export type Settings =
  | { type: 'automatic' }
  | { type: 'rgb'; bands: [number, number, number]; range: RangeMode; ranges: [number, number][] }
  | { type: 'grey'; band: number; range: RangeMode; ranges: [number, number][] }

// What the controls of the panel show. It can differ from what is on the map.
export interface Draft {
  type: Settings['type']
  bands: number[] // red, green and blue, or the one band
  range: RangeMode
  ranges: ([number, number] | null)[] // for each band; null: not known yet
}

export const automatic: Draft = { type: 'automatic', bands: [], range: 'percent', ranges: [] }

export function draftOf(settings: Settings): Draft {
  if (settings.type === 'automatic') return automatic
  const bands = settings.type === 'rgb' ? settings.bands : [settings.band]
  return { type: settings.type, bands, range: settings.range, ranges: settings.ranges }
}

// Both ends to about a thousandth of the span: else they are too long to read in
// their fields. Rounded here, so that the field, the address and the legend have
// the same number.
function rounded(low: number, high: number): [number, number] {
  const span = high - low
  if (!(span > 0)) return [low, high]
  const power = Math.floor(Math.log10(span)) - 3
  // Divided by a whole power of ten: a product with 0.1 gives 0.30000000000000004.
  const scale = 10 ** Math.abs(power)
  const round = (value: number) => {
    const result =
      power < 0 ? Math.round(value * scale) / scale : Math.round(value / scale) * scale
    return Number.isFinite(result) ? result : value
  }
  return [round(low), round(high)]
}

export function rangeOf(mode: Exclude<RangeMode, 'fixed'>, numbers: BandNumbers): [number, number] {
  const { min, max, mean, stddev, low, high } = numbers
  if (mode === 'percent') return rounded(low, high)
  if (mode === 'minmax') return rounded(min, max)
  return rounded(mean - 2 * stddev, mean + 2 * stddev)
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
