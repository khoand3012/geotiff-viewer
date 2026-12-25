import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import App from './App.tsx'

let fetchMock: Mock<typeof fetch>

// The requests never finish. These tests only check which page is shown.
beforeEach(() => {
  fetchMock = vi.fn<typeof fetch>(() => new Promise<Response>(() => {}))
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  window.history.pushState(null, '', '/')
})

function showAt(path: string) {
  window.history.pushState(null, '', path)
  render(<App />)
}

const requests = () => fetchMock.mock.calls.map(([url]) => url)

describe('App', () => {
  it('shows the list at /', () => {
    showAt('/')
    expect(screen.getByRole('heading', { name: 'GeoTIFF Viewer' })).toBeInTheDocument()
    expect(requests()).toEqual(['/api/images'])
  })

  it('shows the image page at /images/{id}', () => {
    showAt('/images/abc')
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    expect(requests()).toEqual(['/api/images/abc'])
  })

  it.each(['/other', '/images', '/images/', '/images/abc/more'])(
    'says "Page not found" at %s',
    (path) => {
      showAt(path)
      expect(screen.getByText('Page not found')).toBeInTheDocument()
      expect(requests()).toEqual([])
    },
  )
})
