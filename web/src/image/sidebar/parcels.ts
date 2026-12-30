// The parcels of one viewer, their NDVI results, and the requests for them and
// for the bands of the layers.
import { useEffect, useRef, useState } from 'react'
import { ApiError, getNdvi, getNdviBands, type Ndvi, type NdviBands } from '../../shared/api.ts'
import { placedOf, statusText, type Layer } from './layers.ts'

type Outline = [number, number][] // EPSG:3857, open

export interface Shape {
  id: number // the number of the parcel
  outline: Outline
  area: number // square metres
}

export interface Failure {
  message: string
  retry: boolean // trying again can help
}

// The NDVI of one parcel in one image, with the bands that it came from. While
// it is 'loading', the object is also the key of its request.
export interface Result {
  image: string
  name: string // stays when the layer is removed
  red: number
  nir: number
  value: 'loading' | 'outside' | Ndvi | Failure // 'outside': not sent
  open: boolean
}

export interface BandState {
  answer: NdviBands | 'loading' | 'failed'
  red: number | null // in the fields
  nir: number | null
  used: { red: number; nir: number } | null // those that are calculated with
}

interface State {
  opened: boolean // the tab: before that, nothing is asked
  next: number // the number of the next parcel
  shapes: Shape[]
  results: Record<number, Result[]> // of each parcel
  bands: Record<string, BandState> // of each image
  // The chosen image and its place in the list, to find the next one after it.
  chosen: { id: string; at: number } | null
}

const REASONS = {
  one_band: 'NDVI needs a red and a near infrared band. This image has 1 band.',
  no_nir: 'This image has no near infrared band.',
  no_position: 'NDVI needs an exact position on the map.',
}
export const BANDS_FAILED = 'The bands could not be loaded.'
const NDVI_FAILED = 'The NDVI could not be calculated. Please try again.'

const asking = (): BandState => ({ answer: 'loading', red: null, nir: null, used: null })

// The fields show the bands that are calculated with. Else nothing new is
// calculated for this image before "Use these bands".
export function bandsInUse({ red, nir, used }: BandState): boolean {
  return used !== null && used.red === red && used.nir === nir
}

// Why a layer cannot be measured, or null when it can.
function reasonOf(layer: Layer, bands: State['bands']): string | null {
  const status = statusText(layer)
  if (status !== null) return status
  const answer = bands[layer.image.id]?.answer ?? 'loading'
  if (answer === 'loading') return 'Loading…'
  if (answer === 'failed') return BANDS_FAILED
  return answer.available ? null : REASONS[answer.reason!]
}

// Can a later answer still make this layer one that can be measured?
function waitsFor(layer: Layer, bands: State['bands']): boolean {
  if (layer.placement === 'loading') return true
  if (!placedOf(layer)) return false
  return (bands[layer.image.id]?.answer ?? 'loading') === 'loading'
}

// The chosen image stays while its layer is there. Else it is the next one that
// can be measured, from the place of the old one and then from the top.
function choose(state: State, layers: Layer[]): State['chosen'] {
  const { chosen, bands } = state
  const at = layers.findIndex((layer) => layer.image.id === chosen?.id)
  if (chosen && at >= 0) return at === chosen.at ? chosen : { id: chosen.id, at }
  const from = chosen?.at ?? 0
  for (const layer of [...layers.slice(from), ...layers.slice(0, from)]) {
    // Not one below it: this one can still be it.
    if (waitsFor(layer, bands)) break
    if (reasonOf(layer, bands) === null) {
      return { id: layer.image.id, at: layers.indexOf(layer) }
    }
  }
  return chosen
}

function touches(outline: Outline, [west, south, east, north]: number[]): boolean {
  const x = outline.map((corner) => corner[0])
  const y = outline.map((corner) => corner[1])
  return (
    Math.max(...x) >= west &&
    Math.min(...x) <= east &&
    Math.max(...y) >= south &&
    Math.min(...y) <= north
  )
}

// What the layers ask of the state: bands to get, lost requests to drop, a chosen
// image, and the results that it lacks. The same state when nothing is to do.
function settle(state: State, layers: Layer[]): State {
  if (!state.opened) return state
  let changed = false
  const there = new Set(layers.map((layer) => layer.image.id))

  const bands = { ...state.bands }
  for (const [id, { answer }] of Object.entries(bands)) {
    // An answer is kept: the bands of an image are remembered.
    if (there.has(id) || typeof answer !== 'string') continue
    delete bands[id]
    changed = true
  }
  for (const layer of layers) {
    if (!placedOf(layer) || bands[layer.image.id]) continue
    bands[layer.image.id] = asking()
    changed = true
  }

  const results = { ...state.results }
  for (const { id } of state.shapes) {
    const list = results[id] ?? []
    const kept = list.filter((result) => result.value !== 'loading' || there.has(result.image))
    if (kept.length === list.length) continue
    results[id] = kept
    changed = true
  }

  const chosen = choose({ ...state, bands }, layers)
  if (chosen !== state.chosen) changed = true

  const layer = layers.find((layer) => layer.image.id === chosen?.id)
  const placed = layer && placedOf(layer)
  const entry = layer && bands[layer.image.id]
  const used = entry && bandsInUse(entry) ? entry.used : null
  if (layer && placed && used) {
    const { id: image, original_name: name } = layer.image
    for (const { id, outline } of state.shapes) {
      const list = results[id] ?? []
      const old = list.find((result) => result.image === image)
      if (old && old.red === used.red && old.nir === used.nir) continue
      const value = touches(outline, placed.extent) ? 'loading' : 'outside'
      const result: Result = { image, name, ...used, value, open: false }
      results[id] = old ? list.map((r) => (r === old ? result : r)) : [...list, result]
      changed = true
    }
  }

  return changed ? { ...state, bands, results, chosen } : state
}

// The other requests are those for bands.
function isResult(pending: object): boolean {
  return 'value' in pending
}

// Puts the answer in the place of the pending result. Nothing when that one is
// gone: an old answer never replaces a newer one.
function finish(state: State, pending: Result, value: Ndvi | Failure): State {
  // A result with numbers is the only open one.
  const numbers = 'valid' in value && value.valid > 0
  for (const [id, list] of Object.entries(state.results)) {
    if (!list.includes(pending)) continue
    const next = list.map((result) => {
      if (result === pending) return { ...result, value, open: numbers }
      // Only an open one gets a new object: a pending one is the key of its request.
      return numbers && result.open ? { ...result, open: false } : result
    })
    return { ...state, results: { ...state.results, [id]: next } }
  }
  return state
}

function answered(state: State, id: string, pending: BandState, answer: BandState['answer']): State {
  if (state.bands[id] !== pending) return state
  const next: BandState = { ...asking(), answer }
  if (typeof answer !== 'string') {
    const { red, nir, confirm } = answer
    next.red = red
    next.nir = nir
    // Named bands are used at once.
    if (!confirm && red && nir) next.used = { red, nir }
  }
  return { ...state, bands: { ...state.bands, [id]: next } }
}

// A failure with a status below 500 would come again.
function failureOf(error: unknown): Failure {
  const answer = error instanceof ApiError ? error : null
  return { message: answer?.message || NDVI_FAILED, retry: !answer || answer.status >= 500 }
}

export interface Parcels {
  shapes: Shape[] // the same list until a parcel is added or removed
  results: Record<number, Result[]>
  chosen: Layer | null // the image that is measured
  bands: BandState | null // of the chosen image
  bandsOf(image: string): BandState | undefined
  waiting: boolean // nothing is chosen yet, and a layer can still be it
  failed: boolean // the bands of a layer could not be loaded
  reasonOf(layer: Layer): string | null
  open(): void // the tab is shown
  add(outline: Outline, area: number): void
  remove(id: number): void
  choose(image: string): void
  pickBand(which: 'red' | 'nir', band: number): void // for the chosen image
  useBands(): void
  retryBands(): void
  retry(parcel: number, result: Result): void
  toggle(parcel: number, image: string): void
}

const empty: State = {
  opened: false,
  next: 1,
  shapes: [],
  results: {},
  bands: {},
  chosen: null,
}

export function useParcels(layers: Layer[]): Parcels {
  const [state, setState] = useState(empty)
  const settled = settle(state, layers)
  if (settled !== state) setState(settled)

  // The running requests, by the pending object that waits for the answer.
  const running = useRef(new Map<object, AbortController>())
  // The pending results, in the order in which they were first wanted.
  const queue = useRef(new Set<object>())

  // A request lives as long as its pending object is in the state. Results are
  // asked one at a time: the server calculates one at a time, and a browser has
  // few connections.
  useEffect(() => {
    const wanted = new Map<object, (controller: AbortController) => void>()
    for (const [id, pending] of Object.entries(state.bands)) {
      if (pending.answer !== 'loading') continue
      wanted.set(pending, ({ signal }) => {
        const end = (answer: BandState['answer']) => {
          if (!signal.aborted) setState((now) => answered(now, id, pending, answer))
        }
        getNdviBands(id, signal).then(end, () => end('failed'))
      })
    }
    for (const { id, outline } of state.shapes) {
      for (const pending of state.results[id] ?? []) {
        if (pending.value !== 'loading') continue
        wanted.set(pending, ({ signal }) => {
          const end = (value: Ndvi | Failure) => {
            if (!signal.aborted) setState((now) => finish(now, pending, value))
          }
          const { image, red, nir } = pending
          getNdvi(image, red, nir, outline, signal).then(end, (error) => end(failureOf(error)))
        })
      }
    }
    for (const [pending, controller] of running.current) {
      if (wanted.has(pending)) continue
      controller.abort()
      running.current.delete(pending)
    }
    for (const pending of queue.current) {
      if (!wanted.has(pending)) queue.current.delete(pending)
    }
    for (const pending of wanted.keys()) {
      if (isResult(pending)) queue.current.add(pending)
    }
    // The first of the queue, after the aborts, so that a waiting result can
    // start in the same run.
    const [first] = queue.current
    for (const [pending, start] of wanted) {
      if (running.current.has(pending) || (isResult(pending) && pending !== first)) continue
      const controller = new AbortController()
      running.current.set(pending, controller)
      start(controller)
    }
  }, [state])

  // Cleared, so that the second start of StrictMode asks again.
  useEffect(() => {
    const requests = running.current
    return () => {
      for (const controller of requests.values()) controller.abort()
      requests.clear()
    }
  }, [])

  const chosen = layers.find((layer) => layer.image.id === state.chosen?.id) ?? null
  const bands = (chosen && state.bands[chosen.image.id]) ?? null

  function changeBands(part: (old: BandState) => Partial<BandState>) {
    if (!chosen) return
    const { id } = chosen.image
    setState((now) => ({
      ...now,
      bands: { ...now.bands, [id]: { ...now.bands[id], ...part(now.bands[id]) } },
    }))
  }

  function changeResults(parcel: number, change: (list: Result[]) => Result[]) {
    setState((now) => ({
      ...now,
      results: { ...now.results, [parcel]: change(now.results[parcel] ?? []) },
    }))
  }

  return {
    shapes: state.shapes,
    results: state.results,
    chosen,
    bands,
    waiting: !chosen && layers.some((layer) => waitsFor(layer, state.bands)),
    failed: layers.some((layer) => state.bands[layer.image.id]?.answer === 'failed'),
    bandsOf: (image) => state.bands[image],
    reasonOf: (layer) => reasonOf(layer, state.bands),
    open: () => setState((now) => (now.opened ? now : { ...now, opened: true })),
    add(outline, area) {
      setState((now) => ({
        ...now,
        next: now.next + 1,
        shapes: [...now.shapes, { id: now.next, outline, area }],
      }))
    },
    remove(id) {
      setState((now) => {
        const results = { ...now.results }
        delete results[id]
        return { ...now, results, shapes: now.shapes.filter((shape) => shape.id !== id) }
      })
    },
    choose(id) {
      const at = layers.findIndex((layer) => layer.image.id === id)
      setState((now) => ({ ...now, chosen: { id, at } }))
    },
    pickBand: (which, band) => changeBands(() => ({ [which]: band })),
    useBands: () => changeBands(({ red, nir }) => (red && nir ? { used: { red, nir } } : {})),
    retryBands() {
      setState((now) => {
        const bands = { ...now.bands }
        for (const [id, { answer }] of Object.entries(bands)) {
          if (answer === 'failed') bands[id] = asking()
        }
        return { ...now, bands }
      })
    },
    retry(parcel, result) {
      changeResults(parcel, (list) =>
        list.map((r) => (r === result ? { ...r, value: 'loading' } : r)),
      )
    },
    toggle(parcel, image) {
      changeResults(parcel, (list) =>
        list.map((r) => (r.image === image ? { ...r, open: !r.open } : r)),
      )
    },
  }
}
