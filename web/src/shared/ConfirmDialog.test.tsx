import '@testing-library/jest-dom/vitest'
import { act, cleanup, createEvent, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { StrictMode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ConfirmDialog from './ConfirmDialog.tsx'

const showModal = vi.fn()

beforeEach(() => {
  showModal.mockReset()
  // jsdom's dialog cannot open or close.
  HTMLDialogElement.prototype.showModal = function () {
    showModal()
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
    this.dispatchEvent(new Event('close'))
  }
})

afterEach(cleanup)

const question = 'Reset the display of this layer?'
const onConfirm = vi.fn()
const onCancel = vi.fn()
const closed = vi.fn()
const cancelled = vi.fn()

function show() {
  onConfirm.mockReset()
  onCancel.mockReset()
  closed.mockReset()
  cancelled.mockReset()
  render(
    <StrictMode>
      <dialog open onClose={closed} onCancel={cancelled} aria-label="viewer">
        <ConfirmDialog
          question={question}
          action="Reset"
          onConfirm={onConfirm}
          onCancel={onCancel}
        />
      </dialog>
    </StrictMode>,
  )
  return screen.getByRole('dialog', { name: question })
}

const button = (name: string) => screen.getByRole('button', { name })

describe('ConfirmDialog', () => {
  it('is a modal window with the question as its name, and the focus on Cancel', () => {
    const inner = show()

    expect(inner).toHaveTextContent(question)
    expect(showModal).toHaveBeenCalledOnce()
    expect(button('Cancel')).toHaveFocus()
  })

  it.each([
    ['Cancel', onCancel, onConfirm],
    ['Reset', onConfirm, onCancel],
  ])('calls only its own function with %s, once', async (name, called, other) => {
    show()

    await userEvent.click(button(name))

    expect(called).toHaveBeenCalledOnce()
    expect(other).not.toHaveBeenCalled()
    expect(closed).not.toHaveBeenCalled()
  })

  // The browser would close the viewer's dialog too.
  it.each(['the button', 'the body'])(
    'takes the Escape key on %s itself, and calls only onCancel, once',
    (where) => {
      show()
      const target = where === 'the body' ? document.body : button('Cancel')

      const event = createEvent.keyDown(target, { key: 'Escape' })
      act(() => void fireEvent(target, event))

      expect(event.defaultPrevented).toBe(true)
      expect(onCancel).toHaveBeenCalledOnce()
      expect(onConfirm).not.toHaveBeenCalled()
    },
  )

  it('leaves other keys, and a used Escape, alone', () => {
    show()
    const used = createEvent.keyDown(document.body, { key: 'Escape' })
    used.preventDefault()

    act(() => void fireEvent(document.body, used))
    const enter = createEvent.keyDown(document.body, { key: 'Enter' })
    fireEvent(document.body, enter)

    expect(enter.defaultPrevented).toBe(false)
    expect(onCancel).not.toHaveBeenCalled()
  })

  it('takes a cancel without a key as Cancel, and keeps its events from the viewer', () => {
    const inner = show()

    // What Escape does in the browser.
    act(() => void fireEvent(inner, new Event('cancel', { cancelable: true })))

    expect(onCancel).toHaveBeenCalledOnce()
    expect(onConfirm).not.toHaveBeenCalled()
    expect(cancelled).not.toHaveBeenCalled()
    expect(closed).not.toHaveBeenCalled()
  })
})
