import { Minus, Plus } from 'lucide-react'
import {
  useEffect,
  useRef,
  useState,
  type PointerEvent as ReactPointerEvent,
  type SyntheticEvent,
} from 'react'
import { getRegion, type Area, type ImageRecord } from '../../shared/api.ts'
import IconButton from '../../shared/IconButton.tsx'
import {
  fitView,
  MAX_SCALE,
  moveBy,
  needsSharp,
  visibleArea,
  zoomAt,
  type Size,
  type View,
} from './view.ts'

const BUTTON_FACTOR = 1.5
const WHEEL_SPEED = 0.0015
const LINE_PIXELS = 16 // for a wheel that reports lines
const WAIT_MS = 200 // without movement, before the sharp picture is asked for

// The size of the frame and the place of the picture in it.
interface State {
  frame: Size
  view: View
}

// One sharp picture. It is loaded when the browser has read it, and broken when
// the browser cannot read it.
interface Sharp {
  url: string
  area: Area
  loaded: boolean
  broken?: boolean
}

function placeOf(view: View, area: Area) {
  return {
    left: view.x + area.x * view.scale,
    top: view.y + area.y * view.scale,
    width: area.width * view.scale,
    height: area.height * view.scale,
  }
}

// Returns the old state when nothing moves, so that nothing is loaded again.
function withView(state: State, view: View): State {
  const old = state.view
  if (view.scale === old.scale && view.x === old.x && view.y === old.y) return state
  return { frame: state.frame, view }
}

const stop = (event: SyntheticEvent) => event.stopPropagation()

// A picture whose size and place the app gives.
const placed = 'absolute max-h-none max-w-none object-fill'

export default function PictureViewer({ image }: { image: ImageRecord }) {
  const { id, width, height } = image
  const frameRef = useRef<HTMLDivElement>(null)
  const drag = useRef<{ pointer: number; x: number; y: number } | null>(null)
  const urls = useRef(new Set<string>())
  const [state, setState] = useState<State | null>(null)
  // The last picture that was read, and a newer one that is still being read.
  const [sharp, setSharp] = useState<Sharp[]>([])
  const [failed, setFailed] = useState(false)
  const [previewFailed, setPreviewFailed] = useState(false)

  const needed = state !== null && needsSharp(state.view, image, window.devicePixelRatio)
  // Without this need, the sharp picture and its message go at once. React
  // allows this change of state while the component renders.
  if (!needed && (sharp.length || failed)) {
    setSharp([])
    setFailed(false)
  }

  useEffect(() => {
    const size = { width, height }
    const observer = new ResizeObserver(([entry]) => {
      const frame = { width: entry.contentRect.width, height: entry.contentRect.height }
      if (!frame.width || !frame.height) return
      setState((old) => {
        // A picture at the fit scale stays fitted.
        const fitted = !old || old.view.scale === fitView(size, old.frame).scale
        const view = fitted ? fitView(size, frame) : zoomAt(old.view, 1, 0, 0, size, frame)
        return { frame, view }
      })
    })
    observer.observe(frameRef.current!)
    return () => observer.disconnect()
  }, [width, height])

  // React adds wheel listeners as passive, which cannot stop the page scrolling.
  useEffect(() => {
    const element = frameRef.current!
    function onWheel(event: WheelEvent) {
      event.preventDefault()
      const box = element.getBoundingClientRect()
      const px = event.clientX - box.left
      const py = event.clientY - box.top
      const { deltaY, deltaMode } = event
      setState((old) => {
        if (!old) return old
        const unit =
          deltaMode === WheelEvent.DOM_DELTA_LINE
            ? LINE_PIXELS
            : deltaMode === WheelEvent.DOM_DELTA_PAGE
              ? old.frame.height
              : 1
        const factor = Math.exp(-deltaY * unit * WHEEL_SPEED)
        return withView(old, zoomAt(old.view, factor, px, py, { width, height }, old.frame))
      })
    }
    element.addEventListener('wheel', onWheel, { passive: false })
    return () => element.removeEventListener('wheel', onWheel)
  }, [width, height])

  // Each movement cancels the wait and the running request.
  useEffect(() => {
    if (!state || !needed) return
    const area = visibleArea(state.view, { width, height }, state.frame)
    const controller = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const picture = await getRegion(id, area, controller.signal)
        if (controller.signal.aborted) return
        const url = URL.createObjectURL(picture)
        urls.current.add(url)
        setSharp((old) => [
          ...old.filter((s) => s.loaded),
          { url, area, loaded: false },
        ])
        setFailed(false)
      } catch {
        if (!controller.signal.aborted) setFailed(true)
      }
    }, WAIT_MS)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [state, needed, id, width, height])

  // Frees the URL of each picture that is no longer shown.
  useEffect(() => {
    for (const url of urls.current) {
      if (sharp.some((s) => s.url === url)) continue
      URL.revokeObjectURL(url)
      urls.current.delete(url)
    }
  }, [sharp])

  useEffect(() => {
    const all = urls.current
    return () => {
      all.forEach((url) => URL.revokeObjectURL(url))
      all.clear()
    }
  }, [])

  function zoomBy(factor: number) {
    setState((old) => {
      if (!old) return old
      const { frame, view } = old
      const size = { width, height }
      return withView(old, zoomAt(view, factor, frame.width / 2, frame.height / 2, size, frame))
    })
  }

  function fit() {
    setState((old) => old && withView(old, fitView({ width, height }, old.frame)))
  }

  function startDrag(event: ReactPointerEvent<HTMLDivElement>) {
    if (event.button !== 0 || drag.current) return
    event.currentTarget.setPointerCapture(event.pointerId)
    drag.current = { pointer: event.pointerId, x: event.clientX, y: event.clientY }
  }

  function moveDrag(event: ReactPointerEvent) {
    const last = drag.current
    if (!last || last.pointer !== event.pointerId) return
    const dx = event.clientX - last.x
    const dy = event.clientY - last.y
    drag.current = { pointer: last.pointer, x: event.clientX, y: event.clientY }
    setState(
      (old) => old && withView(old, moveBy(old.view, dx, dy, { width, height }, old.frame)),
    )
  }

  function endDrag(event: ReactPointerEvent) {
    if (drag.current?.pointer === event.pointerId) drag.current = null
  }

  const view = state?.view
  const fitted = !state || state.view.scale <= fitView(image, state.frame).scale
  const movable =
    state !== null &&
    // Half a pixel more than the frame is a rounding error.
    (width * state.view.scale > state.frame.width + 0.5 ||
      height * state.view.scale > state.frame.height + 0.5)
  let message: string | null = null
  if (previewFailed) message = 'The picture could not be loaded.'
  else if (failed || sharp.some((s) => s.broken)) message = 'The sharp picture could not be loaded.'
  const pixelated = view && view.scale > 1 ? ' pixelated [image-rendering:pixelated]' : ''

  return (
    <div
      className={movable ? 'picture movable cursor-grab active:cursor-grabbing' : 'picture'}
      ref={frameRef}
      onPointerDown={startDrag}
      onPointerMove={moveDrag}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
      onLostPointerCapture={endDrag}
      onDoubleClick={fit}
    >
      {/* Until the frame is measured: a small picture keeps its own size, in
          the middle. */}
      <img
        className={view ? `${placed}${pixelated}` : 'absolute inset-0 m-auto max-h-full max-w-full object-contain'}
        style={view && placeOf(view, { x: 0, y: 0, width, height })}
        src={`/api/images/${id}/preview`}
        alt={image.original_name}
        draggable={false}
        onError={() => setPreviewFailed(true)}
      />
      {/* A sharp picture is hidden until the browser has read it. Then its grey
          background covers the blurry picture, also where the sharp one is
          transparent, so that no blurry edge shows through. */}
      {view &&
        sharp.map((s) => (
          <img
            key={s.url}
            className={`sharp ${placed} ${s.loaded ? 'loaded bg-canvas' : 'opacity-0'}${pixelated}`}
            style={placeOf(view, s.area)}
            src={s.url}
            alt=""
            draggable={false}
            // The older picture is removed only now, so that it stays visible.
            // A picture that was just replaced can still load: it changes nothing.
            onLoad={() =>
              setSharp((old) =>
                old.some((o) => o.url === s.url) ? [{ ...s, loaded: true }] : old,
              )
            }
            onError={() =>
              setSharp((old) => old.map((o) => (o.url === s.url ? { ...o, broken: true } : o)))
            }
          />
        ))}
      {message && (
        <p className="message picture-message absolute right-4 bottom-4 left-4" role="alert">
          {message}
        </p>
      )}
      {/* A press or double-click here must not move the picture. */}
      <div className="zoom" onPointerDown={stop} onDoubleClick={stop}>
        <IconButton
          aria-label="Zoom in"
          tooltip="Zoom in"
          disabled={!state || state.view.scale >= MAX_SCALE}
          onClick={() => zoomBy(BUTTON_FACTOR)}
        >
          <Plus size={18} />
        </IconButton>
        <IconButton
          aria-label="Zoom out"
          tooltip="Zoom out"
          disabled={fitted}
          onClick={() => zoomBy(1 / BUTTON_FACTOR)}
        >
          <Minus size={18} />
        </IconButton>
        <button type="button" disabled={fitted} onClick={fit}>
          Fit
        </button>
      </div>
    </div>
  )
}
