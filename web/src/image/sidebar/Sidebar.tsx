import { useId, useRef, useState, type KeyboardEvent } from 'react'
import type { Images } from '../../shared/useImages.ts'
import ImagesTab, { type Props as ImagesTabProps } from './ImagesTab.tsx'
import type { Layers } from './layers.ts'
import LayersTab from './LayersTab.tsx'

export type Tab = 'layers' | 'images'

interface Props extends Omit<ImagesTabProps, 'images'> {
  tab: Tab // held by the viewer: a dropped file shows the tab Images
  onTab(tab: Tab): void
  images: Images
  layers: Layers
  onZoom(id: string): void
  reveal?: object | null // a new object opens a collapsed sidebar
}

const tabs = [
  ['layers', 'Layers'],
  ['images', 'Images'],
] as const

// The two tabs next to the map. No transform, filter, perspective or contain
// here: the menu of a layer is placed in the window.
export default function Sidebar(props: Props) {
  const { tab, onTab, layers, onZoom, reveal, ...imagesProps } = props
  const [collapsed, setCollapsed] = useState(false)
  const [revealed, setRevealed] = useState(reveal)
  if (reveal !== revealed) {
    setRevealed(reveal)
    setCollapsed(false)
  }
  const id = useId()
  const buttons = useRef(new Map<Tab, HTMLButtonElement>())

  function keyDown(event: KeyboardEvent) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    // With these keys, the arrows are the browser's: Alt+Left goes back.
    if (event.altKey || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    // With two tabs, both keys go to the other one.
    const next = tab === 'layers' ? 'images' : 'layers'
    buttons.current.get(next)!.focus()
    onTab(next)
  }

  // Both panels stay, also when they are hidden: a drag of a layer and a
  // running download go on.
  const panel = (name: Tab) => ({
    role: 'tabpanel',
    id: `${id}-${name}-panel`,
    'aria-labelledby': `${id}-${name}`,
    hidden: collapsed || tab !== name,
    className: 'min-h-0 flex-1 overflow-y-auto',
  })

  return (
    // In a narrow window, it lies over the map. The parent is `relative`.
    <div
      className={`flex flex-none flex-col bg-surface max-sm:absolute max-sm:left-0 max-sm:top-0 max-sm:z-10
        ${collapsed ? '' : 'w-80 max-w-full border-r border-r-line max-sm:bottom-0'}`}
    >
      <div className="flex items-center gap-1 p-2">
        <div role="tablist" className="flex flex-1 gap-1" hidden={collapsed} onKeyDown={keyDown}>
          {tabs.map(([name, label]) => (
            <button
              key={name}
              ref={(button) => {
                if (button) buttons.current.set(name, button)
              }}
              type="button"
              role="tab"
              id={`${id}-${name}`}
              aria-controls={`${id}-${name}-panel`}
              aria-selected={tab === name}
              tabIndex={tab === name ? 0 : -1}
              className="flex-1 bg-transparent text-muted aria-selected:border-accent aria-selected:text-ink"
              onClick={() => onTab(name)}
            >
              {label}
            </button>
          ))}
        </div>
        <button
          type="button"
          className="min-w-10 flex-none border-transparent bg-transparent p-0 pointer-coarse:min-w-11"
          aria-label={collapsed ? 'Show the sidebar' : 'Hide the sidebar'}
          aria-expanded={!collapsed}
          onClick={() => setCollapsed(!collapsed)}
        >
          {collapsed ? '»' : '«'}
        </button>
      </div>
      <div {...panel('layers')}>
        <LayersTab layers={layers} onZoom={onZoom} hidden={collapsed || tab !== 'layers'} />
      </div>
      <div {...panel('images')}>
        <ImagesTab {...imagesProps} />
      </div>
    </div>
  )
}
