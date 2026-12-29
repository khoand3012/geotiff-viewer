import { useState, type DOMAttributes, type DragEvent } from 'react'

type Handlers = Pick<
  DOMAttributes<HTMLElement>,
  'onDragEnter' | 'onDragOver' | 'onDragLeave' | 'onDrop'
>

// Selected text and other things that are dragged are left alone.
const hasFiles = (event: DragEvent) => event.dataTransfer.types.includes('Files')

// Files that are dragged onto one element, anywhere inside it.
export function useFileDrop(onFiles: (files: File[]) => void): {
  dragging: boolean
  handlers: Handlers
} {
  const [dragging, setDragging] = useState(false)

  // Without this, the browser refuses the drop, or opens the file itself and
  // leaves the page.
  function over(event: DragEvent) {
    if (!hasFiles(event)) return
    event.preventDefault()
    setDragging(true)
  }

  return {
    dragging,
    handlers: {
      onDragEnter: over,
      onDragOver: over,
      onDragLeave(event) {
        // The browser also reports a leave on the way to a child. Counting the
        // reports would go wrong when an element is removed during the drag.
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setDragging(false)
      },
      onDrop(event) {
        if (!hasFiles(event)) return
        event.preventDefault()
        setDragging(false)
        const files = Array.from(event.dataTransfer.files)
        if (files.length > 0) onFiles(files)
      },
    },
  }
}
