import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import FailureNotice from './FailureNotice.tsx'
import type { Failure } from './useImages.ts'

afterEach(cleanup)

const failures: Failure[] = [
  { kind: 'upload', id: '', name: 'a.tif', text: 'a.tif could not be uploaded. Bad file.' },
  { kind: 'download', id: '1', name: 'b.tif', text: 'b.tif could not be downloaded. Please try again.' },
]

describe('FailureNotice', () => {
  it('shows nothing without a failure', () => {
    const { container } = render(<FailureNotice failures={[]} onClose={vi.fn()} />)

    expect(container.childNodes).toHaveLength(0)
  })

  // The stack is reversed on the screen: the first is at the bottom.
  it('shows each failure as an alert, the newest first', () => {
    const { container } = render(<FailureNotice failures={failures} onClose={vi.fn()} />)

    expect(container.firstChild).toHaveClass('flex-col-reverse')
    expect(screen.getAllByRole('alert').map((alert) => alert.textContent)).toEqual(
      [failures[1].text, failures[0].text],
    )
  })

  it('closes the one that was pressed', async () => {
    const onClose = vi.fn()
    render(<FailureNotice failures={failures} onClose={onClose} />)

    await userEvent.click(screen.getByRole('button', { name: 'Close the message for b.tif' }))

    expect(onClose).toHaveBeenCalledExactlyOnceWith(failures[1])
  })

  it('does not take the focus', () => {
    const { rerender } = render(<FailureNotice failures={[]} onClose={vi.fn()} />)

    rerender(<FailureNotice failures={failures} onClose={vi.fn()} />)

    expect(screen.getAllByRole('alert')).toHaveLength(2)
    expect(document.activeElement).toBe(document.body)
  })
})
