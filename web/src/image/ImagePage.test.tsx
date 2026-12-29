import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord } from '../shared/api.ts'
import ImagePage from './ImagePage.tsx'

const loadFailedText = 'The image could not be loaded. Is the server running?'

function record(more: Partial<ImageRecord> = {}): ImageRecord {
  return {
    id: 'abc',
    original_name: 'river.tif',
    uploaded_at: '2026-12-25T08:30:15.123456Z',
    file_size: 1000,
    width: 480,
    height: 480,
    band_count: 4,
    band_names: ['blue', 'green', 'red', 'nir'],
    data_type: 'UInt16',
    nodata: null,
    crs: 'WGS 84 / UTM zone 51N (EPSG:32651)',
    pixel_size: [10, 10],
    bands_assumed: false,
    ...more,
  }
}

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  // The answer for the list, the settings and else the map position, unless a
  // test gives another one.
  fetchMock = vi.fn<typeof fetch>(async (url) => {
    if (url === '/api/images') return json(200, [record({ id: 'def', original_name: 'city.tif' })])
    if (url === '/api/config') return json(200, { max_file_bytes: 12_000_000 })
    return json(200, { placed: false, reason: 'no_crs' })
  })
  vi.stubGlobal('fetch', fetchMock)
  // jsdom has no ResizeObserver.
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  )
  document.title = 'GeoTIFF Viewer'
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

async function showImage(more: Partial<ImageRecord> = {}) {
  const image = record(more)
  fetchMock.mockResolvedValueOnce(json(200, image))
  render(<ImagePage id="abc" />)
  await screen.findByRole('heading', { level: 1, name: image.original_name })
  await screen.findByText('No CRS detected', { selector: '.note' }) // the picture comes with it
}

// The text of the value next to a label.
const detail = (label: string) => screen.getByText(label, { selector: 'dt' }).nextElementSibling

describe('the image page', () => {
  it('shows the picture and the details of the image', async () => {
    await showImage()

    expect(detail('Size')).toHaveTextContent('480 × 480 pixels')
    expect(detail('Bands')).toHaveTextContent('4 bands (blue, green, red, nir)')
    expect(detail('Data type')).toHaveTextContent('UInt16')
    expect(detail('CRS')).toHaveTextContent('WGS 84 / UTM zone 51N (EPSG:32651)')
    expect(detail('Pixel size')).toHaveTextContent('10 × 10 (CRS units)')
    expect(screen.getByRole('img', { name: 'river.tif' })).toHaveAttribute(
      'src',
      '/api/images/abc/preview',
    )
    expect(document.title).toBe('river.tif')
    expect(fetchMock.mock.calls.map(([url]) => url)).toEqual([
      '/api/images/abc',
      '/api/images',
      '/api/config',
      '/api/images/abc/map',
    ])
  })

  it('has the sidebar, with the uploaded images', async () => {
    await showImage()

    expect(screen.getByRole('tab', { name: 'Layers' })).toHaveAttribute('aria-selected', 'true')
    fireEvent.click(screen.getByRole('tab', { name: 'Images' }))
    expect(screen.getByRole('button', { name: 'Add city.tif to the layers' })).toBeInTheDocument()
    expect(screen.getByText('GeoTIFF file (.tif or .tiff, up to 12 MB)')).toBeInTheDocument()
  })

  it('has the zoom buttons over the picture', async () => {
    await showImage()
    for (const name of ['Zoom in', 'Zoom out', 'Fit']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('says that it is loading until the record arrives', () => {
    fetchMock.mockReturnValueOnce(new Promise<Response>(() => {}))
    render(<ImagePage id="abc" />)
    expect(screen.getByText('Loading…')).toBeInTheDocument()
  })

  it.each([
    ['only the count when there are no names', { band_names: [] }, '4 bands'],
    ['"unnamed" for a band without a name', { band_names: ['blue', '', 'red', 'nir'] }, '4 bands (blue, unnamed, red, nir)'],
    ['"1 band" for one band', { band_count: 1, band_names: [] }, '1 band'],
  ])('shows %s', async (_, more, text) => {
    await showImage(more)
    expect(detail('Bands')?.textContent).toBe(text)
  })

  it('says "No CRS" and still shows the picture', async () => {
    await showImage({ crs: null })
    expect(detail('CRS')).toHaveTextContent('No CRS')
    expect(screen.getByRole('img')).toHaveAttribute('src', '/api/images/abc/preview')
  })

  it('says "Not known" without a pixel size', async () => {
    await showImage({ pixel_size: null })
    expect(detail('Pixel size')).toHaveTextContent('Not known')
  })

  it('says when the band order is assumed', async () => {
    await showImage({ bands_assumed: true })
    expect(screen.getByText('Band order assumed')).toBeInTheDocument()
  })

  it('has no note when the band order is known', async () => {
    await showImage({ bands_assumed: false })
    expect(screen.queryByText('Band order assumed')).not.toBeInTheDocument()
  })

  it('shows a name with markup as plain text', async () => {
    await showImage({ original_name: '<b>año.tif' })
    expect(screen.getByRole('img')).toHaveAttribute('alt', '<b>año.tif')
    expect(document.querySelector('b')).toBeNull()
  })

  it('says "Image not found" for a 404', async () => {
    fetchMock.mockResolvedValueOnce(json(404, { error: 'Image not found.' }))
    render(<ImagePage id="abc" />)
    expect(await screen.findByText('Image not found')).toBeInTheDocument()
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it.each([
    ['the server answers with an error', () => Promise.resolve(json(500, { error: 'x' }))],
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('says that the image could not be loaded when %s', async (_, answer) => {
    fetchMock.mockImplementationOnce(answer)
    render(<ImagePage id="abc" />)
    expect(await screen.findByRole('alert')).toHaveTextContent(loadFailedText)
    expect(screen.queryByText('Image not found')).not.toBeInTheDocument()
  })
})
