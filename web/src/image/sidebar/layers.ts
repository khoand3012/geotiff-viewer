import { arrayMove } from '@dnd-kit/sortable'
import { useEffect, useReducer, useRef, useState } from 'react'
import { ApiError, getPlacement, type DisplayAnswer, type ImageRecord, type Placed, type Placement } from '../../shared/api.ts'
import { BADGES } from '../../shared/imageText.ts'
import type { Settings } from './display.ts'

export interface Layer {
  image: ImageRecord
  visible: boolean
  placement: Placement | 'loading' | 'failed' | 'not found'
  settings: Settings // of the display that is on the map
  display: DisplayAnswer | null // null: automatic
}

export interface Layers {
  layers: Layer[] // top first
  // On top. A layer stays at its place; a failed one asks for its position again.
  add(image: ImageRecord): void
  remove(id: string): void
  setVisible(id: string, visible: boolean): void
  move(id: string, overId: string): void // id takes the place of overId
  setDisplay(id: string, settings: Settings, display: DisplayAnswer | null): void
}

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
  | { type: 'display'; id: string; settings: Settings; display: DisplayAnswer | null }

const newLayer = (image: ImageRecord): Layer => ({
  image,
  visible: true,
  placement: 'loading',
  settings: { type: 'automatic' },
  display: null,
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
    case 'display':
      return change(action.id, { settings: action.settings, display: action.display })
  }
}

// The layers of one viewer, and the request for the position of each.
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

  // Cleared, so that the second start of StrictMode asks again.
  useEffect(() => {
    const running = requests.current
    return () => {
      for (const { controller } of running.values()) controller.abort()
      running.clear()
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
      const request = requests.current.get(id)
      if (id !== first.id || request?.done) {
        request?.controller.abort()
        requests.current.delete(id)
      }
      dispatch({ type: 'remove', id })
    },
    setVisible: (id, visible) => dispatch({ type: 'show', id, visible }),
    move: (id, overId) => dispatch({ type: 'move', id, overId }),
    setDisplay: (id, settings, display) => dispatch({ type: 'display', id, settings, display }),
  }
}
