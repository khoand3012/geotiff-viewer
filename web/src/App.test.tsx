import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import App from './App.tsx'
import LoadBoundary from './shared/LoadBoundary.tsx'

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
    expect(requests()).toEqual(['/api/images', '/api/config'])
  })

  it('shows the image page at /images/{id}', async () => {
    showAt('/images/abc')
    // The same text while the code of the page loads, and then the image.
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    await waitFor(() => expect(requests()).toEqual(['/api/images/abc', '/api/images', '/api/config']))
    expect(screen.getByText('Loading…')).toBeInTheDocument()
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

describe('LoadBoundary', () => {
  it('asks for a reload when a part of the app cannot be loaded', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {}) // React logs the error
    function Broken(): never {
      throw new TypeError('Failed to fetch dynamically imported module')
    }
    render(
      <LoadBoundary>
        <Broken />
      </LoadBoundary>,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('Reload the page')
    vi.restoreAllMocks()
  })
})
