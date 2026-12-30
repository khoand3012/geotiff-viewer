import {
  closestCenter,
  DndContext,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type Announcements,
  type DragEndEvent,
  type UniqueIdentifier,
} from '@dnd-kit/core'
import {
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { GripVertical, Palette, X } from 'lucide-react'
import { useEffect, useRef, useState, type MouseEvent } from 'react'
import { flushSync } from 'react-dom'
import IconButton from '../../shared/IconButton.tsx'
import { BADGES } from '../../shared/imageText.ts'
import DisplayPanel from './DisplayPanel.tsx'
import LayerMenu from './LayerMenu.tsx'
import Legend from './Legend.tsx'
import { placedOf, statusText, type Layer, type Layers } from './layers.ts'
import PropertiesDialog from './PropertiesDialog.tsx'

interface Props {
  layers: Layers
  onZoom(id: string): void
  hidden?: boolean // the tab is not shown
}

interface Menu {
  id: string
  x: number
  y: number
  row: HTMLElement // gets the focus back
}

export default function LayersTab({
  layers: {
    layers,
    remove,
    setVisible,
    move,
    applyDisplay,
    resetDisplay,
    requestNumbers,
  },
  onZoom,
  hidden = false,
}: Props) {
  const [draggedId, setDraggedId] = useState<string | null>(null)
  const [menu, setMenu] = useState<Menu | null>(null)
  const [shownId, setShownId] = useState<string | null>(null) // its properties are open
  // The panel "Display" of one layer, and what gets the focus back from it.
  const [panel, setPanel] = useState<{ id: string; opener: HTMLElement } | null>(null)
  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )

  // Escape only stops the drag, and the viewer stays open. A drag with the
  // pointer leaves that to us.
  const dragging = draggedId !== null
  useEffect(() => {
    if (!dragging) return
    const keep = (event: KeyboardEvent) => {
      if (event.key === 'Escape') event.preventDefault()
    }
    document.addEventListener('keydown', keep)
    return () => document.removeEventListener('keydown', keep)
  }, [dragging])

  function drop({ active, over }: DragEndEvent) {
    setDraggedId(null)
    if (over && over.id !== active.id) move(String(active.id), String(over.id))
  }

  function openMenu(event: MouseEvent<HTMLElement>, id: string) {
    event.preventDefault()
    // A long press on the handle also asks for a menu.
    if (dragging) return
    const row = event.currentTarget
    const rect = row.getBoundingClientRect()
    let { clientX: x, clientY: y } = event
    // From the keyboard, the browser may give a point that is not on the row.
    if (x < rect.left || x > rect.right || y < rect.top || y > rect.bottom) {
      x = rect.left
      y = rect.bottom
    }
    setMenu({ id, x, y, row })
  }

  // The layer can be gone, for example when its image was deleted.
  const layerOf = (id: string | null | undefined) => layers.find((layer) => layer.image.id === id)
  const menuLayer = layerOf(menu?.id)
  const shown = layerOf(shownId)
  const panelLayer = layerOf(panel?.id)

  // What was open for a layer that is gone does not come back with it. A hidden
  // tab closes it too: a hidden window that is still modal blocks the page.
  if (menu && (hidden || !menuLayer)) setMenu(null)
  if (shownId !== null && (hidden || !shown)) setShownId(null)
  // The panel is not modal, so it stays in a hidden tab.
  if (panel && !panelLayer) setPanel(null)
  // The row can be removed during its drag. dnd-kit then still waits for keys,
  // and would take the next Escape. Its own cancel key ends the drag, and
  // onDragCancel follows.
  const lost = dragging && !layerOf(draggedId)
  useEffect(() => {
    if (!lost) return
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape' }))
  }, [lost])

  // The messages of dnd-kit for screen readers, with the name and not the id.
  // Nothing is said about a layer that is gone.
  const nameOf = (id: UniqueIdentifier) => layerOf(String(id))?.image.original_name
  const place = (id: UniqueIdentifier) =>
    `position ${layers.findIndex((layer) => layer.image.id === id) + 1} of ${layers.length}`
  const overId = useRef<UniqueIdentifier | null>(null)
  const announcements: Announcements = {
    onDragStart({ active }) {
      overId.current = active.id
      const name = nameOf(active.id)
      return name && `Picked up ${name}.`
    },
    onDragOver({ active, over }) {
      // At the start, the row is over itself. That would replace "Picked up".
      if (!over || over.id === overId.current) return
      overId.current = over.id
      const name = nameOf(active.id)
      return name && `${name} is at ${place(over.id)}.`
    },
    onDragEnd({ active, over }) {
      const name = nameOf(active.id)
      return name && `${name} was dropped at ${place((over ?? active).id)}.`
    },
    onDragCancel({ active }) {
      const name = nameOf(active.id)
      return name && `Move cancelled. ${name} is back at its place.`
    },
  }

  function closeMenu(returnFocus: boolean) {
    if (returnFocus) menu?.row.focus({ preventScroll: true })
    setMenu(null)
  }

  function closePanel() {
    // The list must be shown again before something in it can get the focus.
    flushSync(() => setPanel(null))
    panel?.opener.focus({ preventScroll: true })
  }

  return (
    // Everything stays inside the viewer's dialog: nothing outside it can be used.
    // The panel fills the height of the tab.
    <div className={panelLayer ? 'flex min-h-full flex-col' : undefined}>
      {panel && panelLayer && (
        <DisplayPanel
          key={panel.id}
          layer={panelLayer}
          hidden={hidden}
          onApply={(change) => applyDisplay(panel.id, change)}
          onReset={() => resetDisplay(panel.id)}
          onNumbers={(band) => requestNumbers(panel.id, band)}
          onClose={closePanel}
        />
      )}
      {/* Kept while the panel takes its place, so that the focus can go back. */}
      <div hidden={panelLayer !== undefined}>
        {layers.length === 0 ? (
          <p className="px-3 text-[0.875rem] text-muted">
            No layers. Add an image from the tab Images.
          </p>
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            accessibility={{ announcements }}
            onDragStart={({ active }) => setDraggedId(String(active.id))}
            onDragEnd={drop}
            onDragCancel={() => setDraggedId(null)}
          >
            <SortableContext
              items={layers.map((layer) => layer.image.id)}
              strategy={verticalListSortingStrategy}
            >
              <ul className="m-0 list-none p-0">
                {layers.map((layer) => (
                  <Row
                    key={layer.image.id}
                    layer={layer}
                    onMenu={(event) => openMenu(event, layer.image.id)}
                    onZoom={() => onZoom(layer.image.id)}
                    onVisible={(visible) => setVisible(layer.image.id, visible)}
                    onRemove={() => remove(layer.image.id)}
                    onDisplay={(button) => setPanel({ id: layer.image.id, opener: button })}
                  />
                ))}
              </ul>
            </SortableContext>
          </DndContext>
        )}
      </div>
      {menu && menuLayer && (
        <LayerMenu
          x={menu.x}
          y={menu.y}
          onMap={placedOf(menuLayer) !== null}
          onZoom={() => {
            closeMenu(true)
            onZoom(menu.id)
          }}
          onDisplay={() => {
            closeMenu(true)
            setPanel({ id: menu.id, opener: menu.row })
          }}
          onProperties={() => {
            // The focus is on the row first, so the window gives it back there.
            closeMenu(true)
            setShownId(menu.id)
          }}
          onClose={closeMenu}
        />
      )}
      {shown && <PropertiesDialog layer={shown} onClose={() => setShownId(null)} />}
    </div>
  )
}

interface RowProps {
  layer: Layer
  onMenu(event: MouseEvent<HTMLElement>): void
  onZoom(): void
  onVisible(visible: boolean): void
  onRemove(): void
  onDisplay(button: HTMLElement): void
}

const rowButton =
  'min-w-8 border-transparent bg-transparent text-muted pointer-coarse:min-w-11'

function Row({ layer, onMenu, onZoom, onVisible, onRemove, onDisplay }: RowProps) {
  const { id, original_name: name } = layer.image
  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id })
  const placed = placedOf(layer)
  const status = statusText(layer)

  return (
    <li
      ref={setNodeRef}
      // Only up and down: sideways, the sidebar would scroll.
      style={{ transform: CSS.Translate.toString(transform && { ...transform, x: 0 }), transition }}
      // With the focus, the menu key and Shift+F10 open the menu.
      tabIndex={0}
      className={`flex flex-wrap items-center gap-2 select-none border-b border-b-line bg-surface px-2 py-1 ${isDragging ? 'relative z-10' : ''}`}
      onContextMenu={onMenu}
      onDoubleClick={(event) => {
        // Two fast clicks on the checkbox or a button are only for them.
        if (placed && !(event.target as Element).closest('button, input')) onZoom()
      }}
    >
      <IconButton
        ref={setActivatorNodeRef}
        {...attributes}
        {...listeners}
        className={`${rowButton} cursor-grab touch-none`}
        aria-label={`Move ${name}`}
        tooltip="Drag to move"
      >
        <GripVertical size={16} />
      </IconButton>
      <input
        type="checkbox"
        className="size-4 flex-none accent-accent"
        aria-label={`Show ${name}`}
        checked={placed !== null && layer.visible}
        disabled={placed === null}
        onChange={(event) => onVisible(event.target.checked)}
      />
      <div className="min-w-0 flex-1 text-[0.875rem] wrap-anywhere">
        <span>{name}</span>
        {status && <span className="block text-[0.75rem] text-muted">{status}</span>}
        {layer.failure && (
          <span className="message block text-[0.75rem]" role="alert">
            {layer.failure}
          </span>
        )}
      </div>
      {placed?.reason && (
        // As in QGIS: the place of this layer is not real.
        <span
          role="img"
          className="flex-none rounded-full border border-current px-1.5 text-[0.75rem] text-warning"
          aria-label={BADGES[placed.reason]}
          title={BADGES[placed.reason]}
        >
          ?
        </span>
      )}
      <IconButton
        className={rowButton}
        aria-label={`Display of ${name}`}
        tooltip="Display"
        disabled={placed === null}
        onClick={(event) => onDisplay(event.currentTarget)}
      >
        <Palette size={16} />
      </IconButton>
      <IconButton
        className={rowButton}
        aria-label={`Remove ${name} from the layers`}
        tooltip="Remove from the layers"
        onClick={onRemove}
      >
        <X size={16} />
      </IconButton>
      <Legend layer={layer} />
    </li>
  )
}
