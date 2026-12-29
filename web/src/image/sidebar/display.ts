// The settings of the display of a layer. No React.
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'

export type RangeMode = 'percent' | 'minmax' | 'stddev' | 'fixed'

export type Settings =
  | { type: 'automatic' }
  | { type: 'rgb'; bands: [number, number, number]; range: RangeMode; ranges: [number, number][] }
  | { type: 'grey'; band: number; range: RangeMode; ranges: [number, number][] }

export function rangeOf(mode: Exclude<RangeMode, 'fixed'>, numbers: BandNumbers): [number, number] {
  if (mode === 'percent') return [numbers.low, numbers.high]
  if (mode === 'minmax') return [numbers.min, numbers.max]
  return [numbers.mean - 2 * numbers.stddev, numbers.mean + 2 * numbers.stddev]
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
