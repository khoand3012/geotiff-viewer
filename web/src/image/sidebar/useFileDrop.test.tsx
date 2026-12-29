import '@testing-library/jest-dom/vitest'
import { cleanup, createEvent, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useFileDrop } from './useFileDrop.ts'

afterEach(cleanup)

function Area({ onFiles }: { onFiles(files: File[]): void }) {
  const { dragging, handlers } = useFileDrop(onFiles)
  return (
    <div data-testid="area" {...handlers}>
      <p>child</p>
      {dragging ? 'dragging' : 'still'}
    </div>
  )
}

// jsdom has no DataTransfer and no DragEvent: only the used parts.
const files = [new File(['a'], 'a.tif'), new File(['b'], 'b.tif')]
const fileData = { types: ['Files'], files }
const textData = { types: ['text/plain'], files: [] }

type Kind = 'dragEnter' | 'dragOver' | 'dragLeave' | 'drop'

function show() {
  const onFiles = vi.fn()
  render(<Area onFiles={onFiles} />)
  const area = screen.getByTestId('area')
  const child = screen.getByText('child')
  // Gives back the event, to see if the browser's own action is stopped.
  const drag = (
    kind: Kind,
    target: Element,
    { relatedTarget = null, ...init }: { dataTransfer?: object; relatedTarget?: Node | null } = {},
  ) => {
    const event = createEvent[kind](target, { dataTransfer: fileData, ...init })
    // The plain Event of jsdom drops it.
    Object.defineProperty(event, 'relatedTarget', { value: relatedTarget })
    fireEvent(target, event)
    return event
  }
  return { onFiles, area, child, drag }
}

describe('dropping files', () => {
  it('passes all dropped files on and keeps the browser on the page', () => {
    const { onFiles, child, drag } = show()

    expect(drag('dragEnter', child).defaultPrevented).toBe(true)
    expect(drag('dragOver', child).defaultPrevented).toBe(true)
    expect(screen.getByText('dragging')).toBeInTheDocument()
    expect(drag('drop', child).defaultPrevented).toBe(true)

    expect(onFiles).toHaveBeenCalledExactlyOnceWith(files)
    expect(screen.getByText('still')).toBeInTheDocument()
  })

  it('does nothing with selected text', () => {
    const { onFiles, area, drag } = show()

    for (const kind of ['dragEnter', 'dragOver', 'drop'] as const) {
      expect(drag(kind, area, { dataTransfer: textData }).defaultPrevented).toBe(false)
      expect(screen.getByText('still')).toBeInTheDocument()
    }
    expect(onFiles).not.toHaveBeenCalled()
  })

  it('stays while the pointer moves over a child, and ends after leaving', () => {
    const { area, child, drag } = show()

    drag('dragEnter', area)
    // Onto the child, and back: the browser reports a leave each time.
    drag('dragEnter', child)
    drag('dragLeave', area, { dataTransfer: fileData, relatedTarget: child })
    expect(screen.getByText('dragging')).toBeInTheDocument()
    drag('dragEnter', area)
    drag('dragLeave', child, { dataTransfer: fileData, relatedTarget: area })
    expect(screen.getByText('dragging')).toBeInTheDocument()

    // Out of the window.
    drag('dragLeave', area, { dataTransfer: fileData, relatedTarget: null })
    expect(screen.getByText('still')).toBeInTheDocument()
  })

  it('ends when the pointer leaves for a part of the page outside', () => {
    const { area, drag } = show()

    drag('dragEnter', area)
    drag('dragLeave', area, { dataTransfer: fileData, relatedTarget: document.body })

    expect(screen.getByText('still')).toBeInTheDocument()
  })
})
