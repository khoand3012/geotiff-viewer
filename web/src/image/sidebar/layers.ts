import { arrayMove } from '@dnd-kit/sortable'
import { useEffect, useReducer, useRef, useState } from 'react'
import {
  ApiError,
  getBand,
  getDisplay,
  getPlacement,
  type BandNumbers,
  type DisplayAnswer,
  type ImageRecord,
  type Placed,
  type Placement,
} from '../../shared/api.ts'
import { BADGES } from '../../shared/imageText.ts'
import {
  draftOf,
  firstColours,
  firstLight,
  queryOf,
  rangeFor,
  sameDraft,
  startColour,
  type Change,
  type CodeColours,
  type Light,
  type Settings,
} from './display.ts'
import { firstRendering, type Rendering } from './rendering.ts'

export interface Layer {
  image: ImageRecord
  visible: boolean
  placement: Placement | 'loading' | 'failed' | 'not found'
  settings: Settings // of the display that is on the map
  rendering: Rendering
  display: DisplayAnswer | null // null: automatic
  numbers: Record<number, BandNumbers> // of the bands that were asked for
  codeColours?: Record<number, CodeColours> // that the user chose, for each band
  light?: Light // of a hillshade, that the user chose
  pending: Change | null // the change of the running request
  failure: string | null // why the last change is not on the map
}

export interface Layers {
  layers: Layer[] // top first
  // On top. A layer stays at its place; a failed one asks for its position again.
  add(image: ImageRecord): void
  remove(id: string): void
  setVisible(id: string, visible: boolean): void
  move(id: string, overId: string): void // id takes the place of overId
  // Puts the change on the map: at once for Automatic, also while a change is
  // loading, and when the display stays and nothing is loading. It replaces the
  // change that is loading.
  applyDisplay(id: string, change: Change): void
  // Gives the automatic display and the first rendering, and forgets the chosen
  // colours and light.
  resetDisplay(id: string): void
  // Gets the numbers of a band in the background. A failure is silent.
  requestNumbers(id: string, band: number): void
}

// Why a band cannot have codes.
export const NO_CODES = 'More than 256 different values'

export function placedOf({ placement }: Layer): Placed | null {
  return typeof placement !== 'string' && placement.placed ? placement : null
}

// Why a layer cannot be on the map, or null when it can.
export function statusText({ placement }: Layer): string | null {
  if (placement === 'loading') return 'Loading…'
  if (placement === 'failed') return 'The map position could not be loaded.'
  if (placement === 'not found') return 'Image not found'
  return placement.placed ? null : BADGES[placement.reason]
}

type Action =
  | { type: 'add'; image: ImageRecord }
  | { type: 'remove'; id: string }
  | { type: 'show'; id: string; visible: boolean }
  | { type: 'move'; id: string; overId: string }
  | { type: 'answer'; id: string; placement: Layer['placement'] }
  | { type: 'pending'; id: string; change: Change }
  | { type: 'numbers'; id: string; numbers: Layer['numbers'] }
  | {
      type: 'display'
      id: string
      settings: Settings
      display: DisplayAnswer | null
      rendering: Rendering // changes only together with the display
    }
  | { type: 'failure'; id: string; failure: string }
  | { type: 'reset'; id: string }

const newLayer = (image: ImageRecord): Layer => ({
  image,
  visible: true,
  placement: 'loading',
  settings: { type: 'automatic' },
  rendering: firstRendering,
  display: null,
  numbers: {},
  pending: null,
  failure: null,
})

function reduce(layers: Layer[], action: Action): Layer[] {
  const at = (id: string) => layers.findIndex((layer) => layer.image.id === id)
  const change = (id: string, part: Partial<Layer>) =>
    layers.map((layer) => (layer.image.id === id ? { ...layer, ...part } : layer))
  switch (action.type) {
    case 'add': {
      const old = layers[at(action.image.id)]
      if (!old) return [newLayer(action.image), ...layers]
      // Again 'loading', so that it is asked for again.
      return old.placement === 'failed' ? change(action.image.id, { placement: 'loading' }) : layers
    }
    case 'remove':
      return layers.filter((layer) => layer.image.id !== action.id)
    case 'show':
      return change(action.id, { visible: action.visible })
    case 'move': {
      const from = at(action.id)
      const to = at(action.overId)
      return from < 0 || to < 0 ? layers : arrayMove(layers, from, to)
    }
    case 'answer':
      return change(action.id, { placement: action.placement })
    case 'pending': {
      const { change: pending } = action
      const old = layers[at(action.id)]
      // Kept at once, so that another type does not lose a chosen colour.
      return change(action.id, {
        pending,
        failure: null,
        codeColours: pending.codeColours ?? old?.codeColours,
        light: pending.light ?? old?.light,
      })
    }
    case 'numbers':
      return change(action.id, {
        numbers: { ...layers[at(action.id)]?.numbers, ...action.numbers },
      })
    case 'display': {
      const { settings, display, rendering } = action
      return change(action.id, { settings, display, rendering, pending: null, failure: null })
    }
    case 'reset':
      return change(action.id, {
        settings: { type: 'automatic' },
        display: null,
        rendering: firstRendering,
        codeColours: undefined,
        light: undefined,
        pending: null,
        failure: null,
      })
    case 'failure':
      return change(action.id, { pending: null, failure: action.failure })
  }
}

// The layers of one viewer, and the requests for the position and the display of
// each.
// firstPlacement is the last answer for the first image, also without its layer.
export function useLayers(first: ImageRecord): Layers & { firstPlacement: Placement | null } {
  const [layers, dispatch] = useReducer(reduce, first, (image) => [newLayer(image)])
  const [firstPlacement, setFirstPlacement] = useState<Placement | null>(null)
  // One for each image that was asked for.
  const requests = useRef(new Map<string, { controller: AbortController; done: boolean }>())

  useEffect(() => {
    for (const { image, placement } of layers) {
      const { id } = image
      if (placement !== 'loading' || requests.current.has(id)) continue
      const controller = new AbortController()
      const request = { controller, done: false }
      requests.current.set(id, request)
      const answer = (placement: Layer['placement']) => {
        if (controller.signal.aborted) return
        request.done = true
        // A failure does not take away an earlier answer.
        if (id === first.id && typeof placement !== 'string') setFirstPlacement(placement)
        // Changes nothing when the layer is gone.
        dispatch({ type: 'answer', id, placement })
      }
      getPlacement(id, controller.signal).then(answer, (error) => {
        // 404 means that someone has removed the image from the list.
        answer(error instanceof ApiError && error.status === 404 ? 'not found' : 'failed')
      })
    }
  }, [layers, first.id])

  // The running request of the display of each layer. It is here, and not in the
  // panel, so that closing the panel does not end it.
  const displays = useRef(new Map<string, AbortController>())

  // The running requests for numbers, by "id/band". They have their own signal:
  // a new display must not end the request that the panel started.
  const measuring = useRef(
    new Map<string, { controller: AbortController; numbers: Promise<BandNumbers> }>(),
  )

  function numbersOf(id: string, band: number): Promise<BandNumbers> {
    const have = layers.find((layer) => layer.image.id === id)?.numbers[band]
    if (have) return Promise.resolve(have)
    const key = `${id}/${band}`
    const running = measuring.current.get(key)
    if (running) return running.numbers
    const controller = new AbortController()
    const forget = () => {
      if (measuring.current.get(key)?.controller === controller) measuring.current.delete(key)
    }
    const numbers = getBand(id, band, controller.signal).then(
      (answer) => {
        forget()
        if (!controller.signal.aborted) {
          dispatch({ type: 'numbers', id, numbers: { [band]: answer } })
        }
        return answer
      },
      (error: unknown) => {
        // So that it can be asked for again.
        forget()
        throw error
      },
    )
    measuring.current.set(key, { controller, numbers })
    return numbers
  }

  function cancelNumbers(id: string) {
    for (const [key, { controller }] of measuring.current) {
      if (!key.startsWith(`${id}/`)) continue
      controller.abort()
      measuring.current.delete(key)
    }
  }

  function cancelDisplay(id: string) {
    displays.current.get(id)?.abort()
    displays.current.delete(id)
  }

  async function loadDisplay(id: string, change: Change, signal: AbortSignal) {
    const { draft, rendering } = change
    const { type, bands, range } = draft
    const colours = type === 'ramp' ? (draft.colours ?? firstColours) : undefined
    try {
      let settings: Settings
      // A hillshade needs no numbers of its band.
      if (type === 'hillshade') {
        settings = { type, band: bands[0], light: draft.light ?? firstLight }
      } else {
        const unique = [...new Set(bands)]
        const got = await Promise.all(unique.map((band) => numbersOf(id, band)))
        if (signal.aborted) return
        const numbers = Object.fromEntries(unique.map((band, i) => [band, got[i]]))
        if (type === 'codes') {
          const { codes } = numbers[bands[0]]
          if (!codes) {
            dispatch({ type: 'failure', id, failure: NO_CODES })
            return
          }
          const changed = draft.changed ?? {}
          const colors = codes.map((code, i): [number, string] => [
            code,
            changed[code] ?? startColour(i),
          ])
          settings = { type, band: bands[0], colors, changed }
        } else {
          const ranges = bands.map((band, i) => rangeFor({ ...draft, colours }, i, numbers[band]))
          // The panel compares the numbers of a fixed range with those of the
          // loading change, which can lack some when it is applied.
          dispatch({ type: 'pending', id, change: { ...change, draft: { ...draft, ranges } } })
          settings =
            type === 'rgb'
              ? { type, bands: bands as [number, number, number], range, ranges }
              : colours
                ? { type: 'ramp', band: bands[0], range, ranges, colours }
                : { type: 'grey', band: bands[0], range, ranges }
        }
      }
      const display = await getDisplay(id, queryOf(settings), signal)
      if (signal.aborted) return
      dispatch({ type: 'display', id, settings, display, rendering })
    } catch (error) {
      if (signal.aborted) return
      // The server's own text only says more for a band without values.
      const failure =
        error instanceof ApiError && error.status === 422
          ? error.message
          : 'This display could not be made. Please try again.'
      dispatch({ type: 'failure', id, failure })
    }
  }

  // Cleared, so that the second start of StrictMode asks again.
  useEffect(() => {
    const running = requests.current
    const drawing = displays.current
    const counting = measuring.current
    return () => {
      for (const { controller } of running.values()) controller.abort()
      running.clear()
      for (const controller of drawing.values()) controller.abort()
      drawing.clear()
      for (const { controller } of counting.values()) controller.abort()
      counting.clear()
    }
  }, [])

  return {
    layers,
    firstPlacement,
    add(image) {
      // A request that ended without its layer must not stop a new one.
      if (requests.current.get(image.id)?.done) requests.current.delete(image.id)
      dispatch({ type: 'add', image })
    },
    remove(id) {
      // At once: the same image can be added again before the next render.
      // The running request of the first image goes on, for the header. A layer
      // that is added again gets its answer.
      cancelDisplay(id)
      cancelNumbers(id)
      const request = requests.current.get(id)
      if (id !== first.id || request?.done) {
        request?.controller.abort()
        requests.current.delete(id)
      }
      dispatch({ type: 'remove', id })
    },
    setVisible: (id, visible) => dispatch({ type: 'show', id, visible }),
    move: (id, overId) => dispatch({ type: 'move', id, overId }),
    applyDisplay(id, change) {
      cancelDisplay(id)
      dispatch({ type: 'pending', id, change })
      const { draft, rendering } = change
      const layer = layers.find((layer) => layer.image.id === id)!
      // While a change is loading, the map is about to show another display.
      if (!layer.pending && sameDraft(draft, draftOf(layer.settings))) {
        const { settings, display } = layer
        dispatch({ type: 'display', id, settings, display, rendering })
        return
      }
      if (draft.type === 'automatic') {
        const settings: Settings = { type: 'automatic' }
        dispatch({ type: 'display', id, settings, display: null, rendering })
        return
      }
      const controller = new AbortController()
      displays.current.set(id, controller)
      loadDisplay(id, change, controller.signal)
    },
    resetDisplay(id) {
      cancelDisplay(id)
      dispatch({ type: 'reset', id })
    },
    requestNumbers(id, band) {
      // The panel asks again when it opens again. A change that needs the numbers
      // shows its own message.
      numbersOf(id, band).catch(() => {})
    },
  }
}
