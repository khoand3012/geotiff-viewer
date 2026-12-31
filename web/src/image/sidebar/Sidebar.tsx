import { ChevronsLeft, ChevronsRight } from 'lucide-react'
import { useId, useRef, type CSSProperties, type KeyboardEvent } from 'react'
import IconButton from '../../shared/IconButton.tsx'
import type { Images } from '../../shared/useImages.ts'
import ImagesTab, { type Props as ImagesTabProps } from './ImagesTab.tsx'
import type { Layers } from './layers.ts'
import LayersTab from './LayersTab.tsx'
import NdviTab, { type Props as NdviTabProps } from './NdviTab.tsx'

export type Tab = 'layers' | 'images' | 'ndvi'

interface Props extends Omit<ImagesTabProps, 'images'> {
  tab: Tab // held by the viewer: a dropped file shows the tab Images
  onTab(tab: Tab): void
  images: Images
  layers: Layers
  onZoom(id: string): void
  collapsed: boolean // held by the viewer too
  onCollapsed(collapsed: boolean): void
  ndvi: Omit<NdviTabProps, 'layers' | 'hidden'>
}

const tabs = [
  ['layers', 'Layers'],
  ['images', 'Images'],
  ['ndvi', 'NDVI'],
] as const

// The tabs next to the map. No transform, filter, perspective or contain
// here: the menu of a layer is placed in the window.
export default function Sidebar(props: Props) {
  const { tab, onTab, layers, onZoom, collapsed, onCollapsed, ndvi, ...imagesProps } = props
  const id = useId()
  const buttons = useRef(new Map<Tab, HTMLButtonElement>())

  function keyDown(event: KeyboardEvent) {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
    // With these keys, the arrows are the browser's: Alt+Left goes back.
    if (event.altKey || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    // Around: after the last one comes the first one.
    const step = event.key === 'ArrowRight' ? 1 : tabs.length - 1
    const at = tabs.findIndex(([name]) => name === tab)
    const [next] = tabs[(at + step) % tabs.length]
    buttons.current.get(next)!.focus()
    onTab(next)
  }

  // Seen until the sidebar has closed, then out of reach for the keyboard too.
  const shownWhenOpen: CSSProperties = {
    visibility: collapsed ? 'hidden' : 'visible',
    transition: 'visibility 0.25s',
  }

  // All panels stay, also when they are hidden: a drag of a layer and a
  // running download go on.
  const panel = (name: Tab) => ({
    role: 'tabpanel',
    id: `${id}-${name}-panel`,
    'aria-labelledby': `${id}-${name}`,
    hidden: tab !== name,
    style: shownWhenOpen,
    className: 'min-h-0 flex-1 overflow-y-auto',
  })

  return (
    // Only the width changes. What is inside keeps its width and its right edge,
    // so it slides out to the left until only the button is left. In a narrow
    // window, the sidebar lies over the map, and the strip below the button goes
    // away when it has closed. The parent is `relative`.
    <div
      className={`flex flex-none justify-end overflow-hidden max-sm:absolute max-sm:top-0 max-sm:left-0 max-sm:z-10
        ${
          collapsed
            ? 'w-14 [transition:width_0.25s_ease-in-out,height_0s_0.25s] max-sm:h-14 pointer-coarse:w-15 max-sm:pointer-coarse:h-15'
            : 'w-80 max-w-full [transition:width_0.25s_ease-in-out,height_0s] max-sm:h-full'
        }`}
    >
      <div className="flex w-80 max-w-[100vw] flex-none flex-col border-r border-r-line bg-surface">
        <div className="flex h-14 flex-none items-end bg-background px-2 pointer-coarse:h-15">
          <div
            role="tablist"
            className="flex min-w-0 flex-1 items-end gap-1"
            style={shownWhenOpen}
            onKeyDown={keyDown}
          >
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
                // No line between the chosen tab and its panel: same colour.
                className="rounded-b-none border-0 bg-raised/60 px-4 text-muted hover:text-ink focus-visible:-outline-offset-2
                  aria-selected:min-h-11 aria-selected:bg-surface aria-selected:text-ink
                  aria-selected:shadow-[inset_0_3px_var(--color-accent)]"
                onClick={() => onTab(name)}
              >
                {label}
              </button>
            ))}
          </div>
          <div className="flex self-center">
            <IconButton
              className="min-w-10 border-transparent bg-transparent pointer-coarse:min-w-11"
              aria-label={collapsed ? 'Show the sidebar' : 'Hide the sidebar'}
              tooltip={collapsed ? 'Show the sidebar' : 'Hide the sidebar'}
              aria-expanded={!collapsed}
              onClick={() => onCollapsed(!collapsed)}
            >
              {collapsed ? <ChevronsRight size={18} /> : <ChevronsLeft size={18} />}
            </IconButton>
          </div>
        </div>
        <div {...panel('layers')}>
          <LayersTab layers={layers} onZoom={onZoom} hidden={collapsed || tab !== 'layers'} />
        </div>
        <div {...panel('images')}>
          <ImagesTab {...imagesProps} />
        </div>
        <div {...panel('ndvi')}>
          <NdviTab layers={layers.layers} {...ndvi} hidden={collapsed || tab !== 'ndvi'} />
        </div>
      </div>
    </div>
  )
}
