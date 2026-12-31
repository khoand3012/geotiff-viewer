import { hexToHsva, hsvaToHex, type HsvaColor } from '@uiw/color-convert'
import Wheel from '@uiw/react-color-wheel'
import {
  useEffect,
  useEffectEvent,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
} from 'react'
import Slider from './Slider.tsx'

interface Props {
  id: string // for the button that closes it
  title: string
  colour: string // "#rrggbb", as it was when the popup opened
  opener: HTMLElement // the button of the category
  onColour(colour: string): void
  onClose(): void
}

const CODE = /^#?([0-9a-f]{6})$/i
const GAP = 8 // pixels beside the button

// The popup in which a colour is chosen: a wheel, the brightness and the code.
// A popover, so that it is above the sidebar and still inside the viewer.
export default function ColourPopup({ id, title, colour, opener, onColour, onClose }: Props) {
  const popup = useRef<HTMLDivElement>(null)
  const heading = useId()
  // Held here: the code loses the hue at black, and the saturation at black and white.
  const [held, setHeld] = useState(() => ({ hsva: hexToHsva(colour), text: colour }))

  // Before it is painted: it must stay inside the window.
  useLayoutEffect(() => {
    const element = popup.current!
    element.showPopover()
    const place = () => {
      const button = opener.getBoundingClientRect()
      const { width, height } = element.getBoundingClientRect()
      const left = Math.min(button.right + GAP, window.innerWidth - width)
      const top = Math.min(button.top, window.innerHeight - height)
      element.style.left = `${Math.max(0, left)}px`
      element.style.top = `${Math.max(0, top)}px`
    }
    place()
    // Not the code field: a phone would open its keyboard over the wheel.
    element.querySelector('input')!.focus({ preventScroll: true })
    window.addEventListener('resize', place)
    return () => window.removeEventListener('resize', place)
  }, [opener])

  function close() {
    opener.focus({ preventScroll: true })
    onClose()
  }

  const escape = useEffectEvent((event: globalThis.KeyboardEvent) => {
    if (event.key !== 'Escape') return
    // Only the popup closes: not the viewer, and no drawing ends.
    event.preventDefault()
    close()
  })
  const scroll = useEffectEvent((event: Event) => {
    // The popup would stay while its row moves away.
    if (!popup.current!.contains(event.target as Node)) close()
  })
  // On the document: after a click on the wheel, nothing has the focus. In the
  // capture phase: before the other listeners, and scroll does not bubble.
  useEffect(() => {
    const onKey = (event: globalThis.KeyboardEvent) => escape(event)
    const onScroll = (event: Event) => scroll(event)
    document.addEventListener('keydown', onKey, true)
    window.addEventListener('scroll', onScroll, true)
    return () => {
      document.removeEventListener('keydown', onKey, true)
      window.removeEventListener('scroll', onScroll, true)
    }
  }, [])

  // Its row can go: a result closes, or a parcel is removed.
  useEffect(() => {
    if (!opener.isConnected) onClose()
  })

  // Tab out of either end closes it, and goes on from the button.
  function keyDown(event: KeyboardEvent<HTMLElement>) {
    if (event.key !== 'Tab') return
    const fields = popup.current!.querySelectorAll('input')
    if (event.target !== fields[event.shiftKey ? 0 : fields.length - 1]) return
    // Back ends on the button itself.
    if (event.shiftKey) event.preventDefault()
    close()
  }

  function pick(hsva: HsvaColor) {
    const code = hsvaToHex(hsva)
    setHeld({ hsva, text: code })
    onColour(code)
  }

  function type(text: string) {
    const digits = CODE.exec(text.trim())?.[1]
    if (!digits) {
      setHeld({ ...held, text })
      return
    }
    const code = `#${digits.toLowerCase()}`
    setHeld({ hsva: hexToHsva(code), text })
    onColour(code)
  }

  const brightness = Math.round(held.hsva.v)

  return (
    <div
      ref={popup}
      id={id}
      popover="auto"
      role="dialog"
      aria-labelledby={heading}
      // A click outside: the browser closes it.
      onToggle={(event) => {
        if (event.newState === 'closed') onClose()
      }}
      onKeyDown={keyDown}
      className="inset-auto m-0 max-h-dvh w-56 overflow-y-auto rounded-lg border border-line-strong bg-raised p-3 text-[0.875rem] text-ink shadow-lg"
    >
      <p id={heading} className="m-0 mb-2 font-semibold">
        {title}
      </p>
      {/* Not in the order of the Tab key: it has no keys. */}
      <Wheel
        className="mx-auto cursor-pointer"
        tabIndex={-1}
        width={176}
        height={176}
        color={held.hsva}
        onChange={(result) => pick(result.hsva)}
      />
      <div className="mt-2">
        <Slider
          label="Brightness"
          value={brightness}
          min={0}
          max={100}
          step={1}
          text={`${brightness}%`}
          onValue={(v) => pick({ ...held.hsva, v })}
        />
      </div>
      <label className="flex items-center gap-2">
        <span className="text-muted">Code</span>
        <input
          type="text"
          className="min-h-10 w-full min-w-0 rounded-lg border border-line bg-surface px-2 text-ink pointer-coarse:min-h-11"
          spellCheck={false}
          autoComplete="off"
          value={held.text}
          onChange={(event) => type(event.target.value)}
        />
      </label>
    </div>
  )
}
