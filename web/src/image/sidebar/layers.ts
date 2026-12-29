import { arrayMove } from '@dnd-kit/sortable'
import { useEffect, useReducer, useRef } from 'react'
import { ApiError, getPlacement, type ImageRecord, type Placed, type Placement } from '../../shared/api.ts'
import { BADGES } from '../../shared/imageText.ts'

export interface Layer {
  image: ImageRecord
  visible: boolean
  placement: Placement | 'loading' | 'failed' | 'not found'
}

export interface Layers {
  layers: Layer[] // top first
  add(image: ImageRecord): void // on top; does nothing when it is a layer
  remove(id: string): void
  setVisible(id: string, visible: boolean): void
  move(id: string, overId: string): void // id takes the place of overId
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

const newLayer = (image: ImageRecord): Layer => ({ image, visible: true, placement: 'loading' })

function reduce(layers: Layer[], action: Action): Layer[] {
  const at = (id: string) => layers.findIndex((layer) => layer.image.id === id)
  const change = (id: string, part: Partial<Layer>) =>
    layers.map((layer) => (layer.image.id === id ? { ...layer, ...part } : layer))
  switch (action.type) {
    case 'add':
      return at(action.image.id) < 0 ? [newLayer(action.image), ...layers] : layers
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
  }
}

// The layers of one viewer, and the request for the position of each.
export function useLayers(first: ImageRecord): Layers {
  const [layers, dispatch] = useReducer(reduce, first, (image) => [newLayer(image)])
  // One for each image that was asked for.
  const requests = useRef(new Map<string, AbortController>())

  useEffect(() => {
    for (const { image, placement } of layers) {
      const { id } = image
      if (placement !== 'loading' || requests.current.has(id)) continue
      const controller = new AbortController()
      requests.current.set(id, controller)
      const answer = (placement: Layer['placement']) => {
        if (!controller.signal.aborted) dispatch({ type: 'answer', id, placement })
      }
      getPlacement(id, controller.signal).then(answer, (error) => {
        // 404 means that someone has removed the image from the list.
        answer(error instanceof ApiError && error.status === 404 ? 'not found' : 'failed')
      })
    }
  }, [layers])

  // Cleared, so that the second start of StrictMode asks again.
  useEffect(() => {
    const running = requests.current
    return () => {
      for (const controller of running.values()) controller.abort()
      running.clear()
    }
  }, [])

  return {
    layers,
    add: (image) => dispatch({ type: 'add', image }),
    remove(id) {
      // At once: the same image can be added again before the next render.
      requests.current.get(id)?.abort()
      requests.current.delete(id)
      dispatch({ type: 'remove', id })
    },
    setVisible: (id, visible) => dispatch({ type: 'show', id, visible }),
    move: (id, overId) => dispatch({ type: 'move', id, overId }),
  }
}
