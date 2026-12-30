// The settings of the display of a layer. No React.
import type { BandNumbers, ImageRecord } from '../../shared/api.ts'
import type { RampName } from './ramps.ts'
import { sameRendering, type Rendering } from './rendering.ts'

export type RangeMode = 'percent' | 'minmax' | 'stddev' | 'fixed'

export type Settings =
  | { type: 'automatic' }
  | { type: 'rgb'; bands: [number, number, number]; range: RangeMode; ranges: [number, number][] }
  | { type: 'grey'; band: number; range: RangeMode; ranges: [number, number][] }
  | { type: 'ramp'; band: number; range: RangeMode; ranges: [number, number][]; colours: Colours }
  | { type: 'codes'; band: number; colors: [number, string][]; changed: CodeColours }
  | { type: 'hillshade'; band: number; light: Light }

// The light of a hillshade.
export interface Light {
  azimuth: number // where it comes from, in degrees from north
  altitude: number // above the horizon, in degrees
  z: number // the exaggeration of the elevation
}

export const firstLight: Light = { azimuth: 315, altitude: 45, z: 1 }

// The colour "#rrggbb" of each code that the user changed, of one band.
export type CodeColours = Record<number, string>

// ColorBrewer "Dark2".
const DARK2 = '#1b9e77 #d95f02 #7570b3 #e7298a #66a61e #e6ab02 #a6761d #666666'.split(' ')

// The colour that a code has until the user changes it, by its place in the list
// of codes: Dark2, then the same 8 colours 1/2, 1/4, 3/4, 1/8 … of the way to
// the lightest. 256 codes get 256 different colours, none white.
export function startColour(index: number): string {
  const groups = 256 / DARK2.length
  const grey = DARK2.length - 1 // its place in Dark2: the last
  let group = Math.floor(index / DARK2.length)
  let place = index % DARK2.length
  // A lighter grey looks like the grey of "Other". So its places get another
  // colour, at a share that no group has.
  if (place === grey && group > 0) {
    place = (group + 1) % grey
    group += groups
  }
  const base = DARK2[place]
  let share = 0
  for (let part = 0.5; group > 0; group >>= 1) {
    if (group & 1) share += part
    part /= 2
  }
  // At most 80% of the way to white.
  const light = share * 0.8
  const channel = (at: number) => {
    const value = parseInt(base.slice(at, at + 2), 16)
    return Math.round(value + (255 - value) * light)
      .toString(16)
      .padStart(2, '0')
  }
  return `#${channel(1)}${channel(3)}${channel(5)}`
}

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
  changed?: CodeColours // only for codes
  light?: Light // only for hillshade
}

// What "Apply" sends. The chosen colours and light are kept with the layer, also
// when its type does not use them.
export interface Change {
  draft: Draft
  rendering: Rendering
  codeColours?: Record<number, CodeColours> // chosen colours, for each band
  light?: Light // chosen light
}

export const automatic: Draft = { type: 'automatic', bands: [], range: 'percent', ranges: [] }

export function draftOf(settings: Settings): Draft {
  if (settings.type === 'automatic') return automatic
  if (settings.type === 'codes') {
    const { type, band, changed } = settings
    return { type, bands: [band], range: 'percent', ranges: [], changed }
  }
  if (settings.type === 'hillshade') {
    const { type, band, light } = settings
    return { type, bands: [band], range: 'percent', ranges: [], light }
  }
  const bands = settings.type === 'rgb' ? settings.bands : [settings.band]
  const colours = settings.type === 'ramp' ? settings.colours : undefined
  return { type: settings.type, bands, range: settings.range, ranges: settings.ranges, colours }
}

// The same display? Calculated ranges do not count: only the way they are
// calculated, and the numbers of a fixed range.
export function sameDraft(a: Draft, b: Draft): boolean {
  return JSON.stringify(shownBy(a)) === JSON.stringify(shownBy(b))
}

// The same change? Also what the type does not use counts: it is kept with the
// layer by "Apply".
export function sameChange(a: Change, b: Change): boolean {
  return (
    sameDraft(a.draft, b.draft) &&
    sameRendering(a.rendering, b.rendering) &&
    JSON.stringify(keptBy(a)) === JSON.stringify(keptBy(b))
  )
}

// An empty list of colours is none, and the first light is no light: a look at
// "Codes" or "Hillshade" chooses nothing.
function keptBy({ codeColours = {}, light = firstLight }: Change) {
  return [
    Object.entries(codeColours)
      .map(([band, colours]) => [Number(band), sorted(colours)] as const)
      .filter(([, colours]) => colours.length > 0)
      .sort(([a], [b]) => a - b),
    [light.azimuth, light.altitude, light.z],
  ]
}

// The codes can be negative, and then their order is that of the choices.
const sorted = (colours: CodeColours) =>
  Object.entries(colours).sort(([a], [b]) => Number(a) - Number(b))

// All of a draft that the map shows, always in the same order.
function shownBy({ type, bands, range, ranges, colours, changed, light }: Draft) {
  const fixed = range === 'fixed'
  return [
    type,
    bands,
    range,
    fixed && ranges,
    colours && [
      colours.ramp,
      colours.reverse,
      colours.classes,
      colours.classes > 0 && colours.mode,
      // The numbers of a fixed range are used as they are.
      isDiverging(colours.ramp) && !fixed && colours.middle,
    ],
    sorted(changed ?? {}),
    light && [light.azimuth, light.altitude, light.z],
  ]
}

// To about a thousandth of the span, but never more than to whole numbers, which
// stay exact.
function rounder(span: number, whole = Math.round): (value: number) => number {
  if (!(span > 0)) return (value) => value
  // Divided by a whole power of ten: a product with 0.1 gives 0.30000000000000004.
  const scale = 10 ** -Math.min(0, Math.floor(Math.log10(span)) - 3)
  return (value) => {
    const result = whole(value * scale) / scale
    return Number.isFinite(result) ? result : value
  }
}

// Both ends rounded: else they are too long to read in their fields. Rounded
// here, so that the field, the address and the legend have the same number.
function rounded(low: number, high: number): [number, number] {
  const round = rounder(high - low)
  return [round(low), round(high)]
}

// Without the tail of the floating point, as in 0.30000000000000004.
export const clean = (value: number) => Number(value.toPrecision(15))

// A limit between two classes, as the legend of this range shows it. Rounded
// down: the value above the label must be in the next class.
export function roundedLimit(limit: number, [low, high]: [number, number]): number {
  return rounder(high - low, (value) => Math.floor(clean(value)))(limit)
}

// The smallest range with this middle that has the given one.
export function aroundMiddle([low, high]: [number, number], middle: number): [number, number] {
  const distance = Math.max(Math.abs(middle - low), Math.abs(high - middle))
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
  if (settings.type === 'codes') {
    query.append('band', String(settings.band))
    for (const [code, colour] of settings.colors) {
      query.append('color', `${code}:${colour.slice(1)}`)
    }
    return query.toString()
  }
  if (settings.type === 'hillshade') {
    const { azimuth, altitude, z } = settings.light
    query.append('band', String(settings.band))
    query.append('azimuth', String(azimuth))
    query.append('altitude', String(altitude))
    query.append('z', String(z))
    return query.toString()
  }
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
