import { useEffect, useRef, useState, type ComponentProps, type CSSProperties } from 'react'

interface Props extends ComponentProps<'button'> {
  'aria-label': string // the whole action, with the name of the image
  tooltip: string // short
}

const GAP = 6
const EDGE = 80 // nearer to a side of the window, the text is not centred

// Below the button, or above it at the bottom of the window. Placed in the
// window, so that a scrolling list does not cut it off.
function placeAt(button: HTMLElement): CSSProperties {
  const { left, right, top, bottom } = button.getBoundingClientRect()
  const { clientWidth, clientHeight } = document.documentElement
  const middle = (left + right) / 2
  return {
    ...(bottom + 40 > clientHeight ? { bottom: clientHeight - top + GAP } : { top: bottom + GAP }),
    ...(middle < EDGE
      ? { left }
      : middle > clientWidth - EDGE
        ? { right: clientWidth - right }
        : { left: middle, translate: '-50%' }),
  }
}

// A button that shows only an icon. Its tooltip appears with the mouse and with
// the keyboard. It is inside the parent, not in the body: nothing outside an
// open dialog can be seen above it.
export default function IconButton({ tooltip, className = '', children, ...button }: Props) {
  const box = useRef<HTMLSpanElement>(null)
  const [place, setPlace] = useState<CSSProperties | null>(null)
  const show = () => setPlace(placeAt(box.current!))
  const hide = () => setPlace(null)

  // The focus can scroll the button into view, after the tooltip was placed.
  const open = place !== null
  useEffect(() => {
    if (!open) return
    const follow = () => setPlace(placeAt(box.current!))
    window.addEventListener('scroll', follow, true)
    return () => window.removeEventListener('scroll', follow, true)
  }, [open])

  return (
    <span
      ref={box}
      className="inline-flex flex-none"
      onPointerEnter={(event) => {
        // Not for a finger, and not while something is dragged over the button.
        if (event.pointerType !== 'touch' && event.buttons === 0) show()
      }}
      onPointerLeave={hide}
      onPointerDown={hide}
      onClick={hide}
      onKeyDown={hide}
      onFocus={(event) => {
        if (event.target.matches(':focus-visible')) show()
      }}
      onBlur={hide}
    >
      <button
        type="button"
        // A disabled button gets no pointer events: the span gets them instead.
        className={`inline-flex items-center justify-center p-0 disabled:pointer-events-none ${className}`}
        {...button}
      >
        {children}
      </button>
      {place && (
        // The button has the same text for screen readers.
        <span
          aria-hidden="true"
          data-tooltip
          style={place}
          className="pointer-events-none fixed z-50 rounded-md border border-line-strong bg-raised px-2 py-1 text-[0.75rem]
            leading-snug font-medium whitespace-nowrap text-ink shadow-lg
            motion-safe:[animation:appear_0.15s_ease-out_0.3s_backwards]"
        >
          {tooltip}
        </span>
      )}
    </span>
  )
}
