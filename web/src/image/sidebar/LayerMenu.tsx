import { useEffect, useLayoutEffect, useRef, type KeyboardEvent } from 'react'

interface Props {
  x: number // where it opens, in the window
  y: number
  onMap: boolean // else it cannot be zoomed to, and has no display
  onZoom(): void
  onDisplay(): void
  onProperties(): void
  onClose(returnFocus: boolean): void
}

// Not the `disabled` attribute: the first entry gets the focus also when it
// cannot be used.
const entry =
  'block w-full border-transparent bg-transparent px-3 text-left aria-disabled:cursor-default aria-disabled:text-disabled'

// Our own menu of a layer, in place of the browser's.
export default function LayerMenu({ x, y, onMap, onZoom, onDisplay, onProperties, onClose }: Props) {
  const menu = useRef<HTMLDivElement>(null)
  const entries = () => [...menu.current!.querySelectorAll('button')]

  // Before it is painted: it must stay inside the window.
  useLayoutEffect(() => {
    const element = menu.current!
    const { width, height } = element.getBoundingClientRect()
    element.style.left = `${Math.max(0, Math.min(x, window.innerWidth - width))}px`
    element.style.top = `${Math.max(0, Math.min(y, window.innerHeight - height))}px`
    entries()[0].focus()
  }, [x, y])

  useEffect(() => {
    const press = (event: Event) => {
      if (!menu.current!.contains(event.target as Node)) onClose(false)
    }
    // The menu would stay while its row moves away.
    const scroll = () => onClose(true)
    // In the capture phase: scroll does not bubble.
    document.addEventListener('pointerdown', press, true)
    window.addEventListener('scroll', scroll, true)
    return () => {
      document.removeEventListener('pointerdown', press, true)
      window.removeEventListener('scroll', scroll, true)
    }
  }, [onClose])

  function keyDown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      // Only the menu closes, not the viewer.
      event.preventDefault()
      onClose(true)
    } else if (event.key === 'Tab') {
      // The focus goes on from the row.
      onClose(true)
    } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault()
      const all = entries()
      const step = event.key === 'ArrowDown' ? 1 : -1
      const at = all.indexOf(document.activeElement as HTMLButtonElement)
      all[(at + step + all.length) % all.length].focus()
    }
  }

  return (
    <div
      ref={menu}
      role="menu"
      className="fixed z-20 w-44 rounded-lg border border-line-strong bg-raised p-1 shadow-lg"
      onKeyDown={keyDown}
      // A press on its edge must not take the focus away: Escape would then
      // close the viewer.
      onMouseDown={(event) => event.preventDefault()}
      onContextMenu={(event) => event.preventDefault()}
    >
      <button
        type="button"
        role="menuitem"
        className={entry}
        aria-disabled={!onMap}
        onClick={onMap ? onZoom : undefined}
      >
        Zoom to layer
      </button>
      <button
        type="button"
        role="menuitem"
        className={entry}
        aria-disabled={!onMap}
        onClick={onMap ? onDisplay : undefined}
      >
        Display
      </button>
      <button type="button" role="menuitem" className={entry} onClick={onProperties}>
        Properties
      </button>
    </div>
  )
}
