import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, it, vi } from 'vitest'
import IconButton from './IconButton.tsx'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

const tooltip = () => document.querySelector<HTMLElement>('[data-tooltip]')
const onClick = vi.fn()

function show(more: { disabled?: boolean } = {}) {
  const user = userEvent.setup()
  render(
    <IconButton aria-label="Delete a.tif" tooltip="Delete" onClick={onClick} {...more}>
      <svg />
    </IconButton>,
  )
  return { user, button: screen.getByRole('button', { name: 'Delete a.tif' }) }
}

it('shows its tooltip with the mouse, until the mouse leaves or presses', async () => {
  const { user, button } = show()
  expect(tooltip()).toBeNull()

  await user.hover(button)
  expect(tooltip()).toHaveTextContent('Delete')
  // The button has a name already.
  expect(tooltip()).toHaveAttribute('aria-hidden', 'true')
  await user.unhover(button)
  expect(tooltip()).toBeNull()

  await user.hover(button)
  await user.click(button)
  expect(tooltip()).toBeNull()
  expect(onClick).toHaveBeenCalledTimes(1)
})

it('shows its tooltip with the keyboard, until a key or the next element', async () => {
  const { user } = show()

  await user.tab()
  expect(tooltip()).toHaveTextContent('Delete')
  await user.tab()
  expect(tooltip()).toBeNull()

  await user.tab({ shift: true })
  expect(tooltip()).not.toBeNull()
  await user.keyboard('{Enter}')
  expect(tooltip()).toBeNull()
})

it('shows its tooltip also when it is disabled', () => {
  const { button } = show({ disabled: true })
  // The browser gives the pointer events to the element around the button.
  fireEvent.pointerEnter(button.parentElement!)
  expect(tooltip()).toHaveTextContent('Delete')
})

it('shows none for a finger, or during a drag', () => {
  const { button } = show()
  fireEvent.pointerEnter(button, { pointerType: 'touch' })
  fireEvent.pointerEnter(button, { buttons: 1 })
  expect(tooltip()).toBeNull()
})

it('stays inside the window, and follows its button when the page scrolls', () => {
  vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(1000)
  vi.spyOn(document.documentElement, 'clientHeight', 'get').mockReturnValue(800)
  const { button } = show()
  const at = (left: number, top: number) =>
    vi
      .spyOn(button.parentElement!, 'getBoundingClientRect')
      .mockReturnValue(new DOMRect(left, top, 40, 40))

  at(480, 100)
  fireEvent.pointerEnter(button)
  expect(tooltip()!.style).toMatchObject({ left: '500px', top: '146px', bottom: '' })

  at(950, 100)
  fireEvent.scroll(window)
  expect(tooltip()!.style).toMatchObject({ left: '', right: '10px' })
  at(10, 740)
  fireEvent.scroll(window)
  expect(tooltip()!.style).toMatchObject({ left: '10px', top: '', bottom: '66px' })
})
