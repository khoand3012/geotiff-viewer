import '@testing-library/jest-dom/vitest'
import { act, cleanup, createEvent, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import { ApiError, getImage, type ImageRecord } from '../shared/api.ts'
import { saveImage } from '../shared/saveImage.ts'
import type { Images } from '../shared/useImages.ts'
import ListPage from './ListPage.tsx'

vi.mock('../shared/saveImage.ts', () => ({ saveImage: vi.fn() }))

const emptyText = 'No images yet. Upload a GeoTIFF to start.'
const notSentText = 'The upload did not finish. Check that the server is running and try again.'
const removeQuestion = 'Remove this image from the list? The file stays on the server.'
const removeFailedText = 'The image could not be removed. Please try again.'
const loadFailedText = 'The images could not be loaded. Is the server running?'
const maxFileBytes = 5_000_000_000

// The answer of /api/config.
const config = (max_file_bytes: number) =>
  json(200, { basemap_url: '', basemap_attribution: '', max_file_bytes })

function record(id: string, name: string, more: Partial<ImageRecord> = {}): ImageRecord {
  return {
    id,
    original_name: name,
    uploaded_at: '2026-12-25T08:30:15.123456Z',
    file_size: 1000,
    width: 480,
    height: 480,
    band_count: 4,
    band_names: [],
    data_type: 'uint16',
    nodata: null,
    crs: null,
    pixel_size: null,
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

function deferred() {
  let resolve!: (response: Response) => void
  const promise = new Promise<Response>((r) => (resolve = r))
  return { promise, resolve }
}

let fetchMock: Mock<typeof fetch>
let lastUpload: FakeRequest

// An upload uses XMLHttpRequest, because fetch does not report progress. This
// one takes its answer from fetchMock, like all other requests.
class FakeRequest extends EventTarget {
  upload = new EventTarget()
  status = 0
  responseText = ''
  private method = ''
  private url = ''

  open(method: string, url: string) {
    this.method = method
    this.url = url
  }

  send(body: FormData) {
    fetch(this.url, { method: this.method, body }).then(
      async (response) => {
        this.status = response.status
        this.responseText = await response.text()
        this.dispatchEvent(new Event('load'))
      },
      () => this.dispatchEvent(new Event('error')),
    )
  }

  progress(loaded: number, total: number) {
    act(() => {
      this.upload.dispatchEvent(new ProgressEvent('progress', { lengthComputable: true, loaded, total }))
    })
  }
}

beforeEach(() => {
  vi.mocked(saveImage).mockReset()
  // The answer for the settings, and else for the map position, unless a test
  // gives another one.
  fetchMock = vi.fn<typeof fetch>(async (url) =>
    url === '/api/config' ? config(maxFileBytes) : json(200, { placed: false, reason: 'no_crs' }),
  )
  vi.stubGlobal('fetch', fetchMock)
  vi.stubGlobal('XMLHttpRequest', function () {
    return (lastUpload = new FakeRequest())
  })
  // jsdom has no ResizeObserver, and its dialog cannot open or close.
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  )
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
    this.dispatchEvent(new Event('close'))
  }
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// The page asks for the list first. Each test then adds the next answers.
function showPage(images: ImageRecord[] = []) {
  fetchMock.mockResolvedValueOnce(json(200, images))
  // applyAccept is off so that the tests can choose a wrong file.
  const user = userEvent.setup({ applyAccept: false })
  render(<ListPage />)
  return user
}

const fileInput = () => screen.getByLabelText<HTMLInputElement>(/geotiff file/i)
const uploadButton = () => screen.getByRole('button', { name: /^upload/i })
const tiff = (name = 'a.tif') => new File(['data'], name, { type: 'image/tiff' })
// The toast of a failed upload is an alert too.
const formAlert = () => within(fileInput().closest('form')!).findByRole('alert')
const requests = () =>
  fetchMock.mock.calls.map(([url, init]) => `${init?.method ?? 'GET'} ${String(url)}`)

describe('the list', () => {
  it('says so when there are no images', async () => {
    showPage()
    expect(await screen.findByText(emptyText)).toBeInTheDocument()
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config'])
  })

  it('shows the details of an image and links to it', async () => {
    showPage([record('abc', 'river.tif')])

    expect(await screen.findByText('river.tif')).toBeInTheDocument()
    expect(screen.getByText(new Date('2026-12-25T08:30:15.123456Z').toLocaleString())).toBeInTheDocument()
    expect(screen.getByText('480 × 480 pixels')).toBeInTheDocument()
    expect(screen.getByText('4 bands')).toBeInTheDocument()
    const link = screen.getByRole('link')
    expect(link).toHaveAttribute('href', '/images/abc')
    expect(screen.getByRole('img')).toHaveAttribute('src', '/api/images/abc/thumbnail')
    expect(screen.queryByText(emptyText)).not.toBeInTheDocument()
  })

  it('writes "1 band" for one band', async () => {
    showPage([record('abc', 'grey.tif', { band_count: 1 })])
    expect(await screen.findByText('1 band')).toBeInTheDocument()
  })

  it('keeps the order of the server', async () => {
    showPage([record('2', 'new.tif'), record('1', 'old.tif')])
    await screen.findByText('new.tif')
    expect(screen.getAllByRole('img').map((i) => i.getAttribute('alt'))).toEqual(['new.tif', 'old.tif'])
  })

  it('shows a name with markup as plain text', async () => {
    showPage([record('abc', '<b>año.tif')])
    expect(await screen.findByText('<b>año.tif')).toBeInTheDocument()
    expect(document.querySelector('b')).toBeNull()
  })

  it.each([
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the server answers with an error', () => Promise.resolve(json(500, { error: 'x' }))],
  ])('says that the images could not be loaded when %s', async (_, answer) => {
    fetchMock.mockImplementationOnce(answer)
    render(<ListPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent(loadFailedText)
    expect(screen.queryByText(emptyText)).not.toBeInTheDocument()
  })
})

describe('the whole image', () => {
  async function open() {
    const user = showPage([record('abc', 'river.tif'), record('def', 'city.tif')])
    await user.click(await screen.findByRole('link', { name: 'river.tif' }))
    await screen.findByRole('dialog') // its code is a separate file
    await screen.findByText('No CRS detected', { selector: '.note' }) // the picture comes with it
    return user
  }

  it('opens over the list, with its details and zoom buttons', async () => {
    await open()
    const dialog = within(screen.getByRole('dialog', { name: 'river.tif' }))
    expect(dialog.getByRole('img', { name: 'river.tif' })).toHaveAttribute(
      'src',
      '/api/images/abc/preview',
    )
    expect(dialog.getByText('No CRS')).toBeInTheDocument()
    expect(dialog.getByRole('button', { name: 'Zoom in' })).toBeInTheDocument()
    // The list already has the details. Only the map position is new.
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config', 'GET /api/images/abc/map'])
  })

  it('closes with the button, and then another image can open', async () => {
    const user = await open()
    await user.click(screen.getByRole('button', { name: 'Close' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    await user.click(screen.getByRole('link', { name: 'city.tif' }))
    expect(screen.getByRole('dialog', { name: 'city.tif' })).toBeInTheDocument()
  })

  it('closes when the browser closes the dialog, for example with Escape', async () => {
    await open()
    fireEvent(screen.getByRole('dialog'), new Event('close'))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('covers the whole screen, and stays open with a click at its edge', async () => {
    const user = await open()
    const dialog = screen.getByRole('dialog')
    expect(dialog).toHaveClass('m-0', 'h-dvh', 'max-h-none', 'w-full', 'max-w-none')
    await user.click(dialog)
    expect(dialog).toBeInTheDocument()
  })

  it('closes only "Properties" with Escape there', async () => {
    const user = await open()
    fireEvent.contextMenu(screen.getByRole('checkbox', { name: 'Show river.tif' }))
    await user.click(screen.getByRole('menuitem', { name: 'Properties' }))
    const [viewer, properties] = screen.getAllByRole<HTMLDialogElement>('dialog')

    // What Escape does in the browser.
    fireEvent(properties, new Event('cancel', { cancelable: true }))
    act(() => properties.close())

    expect(screen.getAllByRole('dialog')).toEqual([viewer])
  })

  it('keeps the list and a running upload when the code of the dialog cannot be loaded', async () => {
    vi.resetModules()
    vi.doMock('../image/ImageDialog.tsx', () => {
      throw new TypeError('Failed to fetch dynamically imported module')
    })
    vi.spyOn(console, 'error').mockImplementation(() => {}) // React logs the error
    try {
      const FreshListPage = (await import('./ListPage.tsx')).default
      fetchMock.mockResolvedValueOnce(json(200, [record('abc', 'river.tif')]))
      const user = userEvent.setup()
      render(<FreshListPage />)
      const link = await screen.findByRole('link', { name: 'river.tif' })
      const upload = deferred()
      fetchMock.mockReturnValueOnce(upload.promise)
      await user.upload(fileInput(), tiff('new.tif'))
      await user.click(uploadButton())

      await user.click(link)

      expect(await screen.findByRole('alert')).toHaveTextContent(
        'The image could not be opened. Reload the page to try again.',
      )
      expect(link).toBeInTheDocument()
      expect(screen.getByRole('progressbar')).toBeInTheDocument()
      upload.resolve(json(201, record('2', 'new.tif')))
      expect(await screen.findByRole('link', { name: 'new.tif' })).toBeInTheDocument()
    } finally {
      vi.doUnmock('../image/ImageDialog.tsx')
      vi.resetModules()
    }
  })

  // The code of the dialog has loaded, and it fails later. So a stand-in starts a
  // download for one image, and throws for another.
  it('still shows the toasts when the viewer cannot be shown', async () => {
    vi.resetModules()
    vi.doMock('../image/ImageDialog.tsx', () => ({
      default: ({ image, images }: { image: ImageRecord; images: Images }) => {
        if (image.id === 'def') throw new Error('broken')
        return <button onClick={() => images.download(image)}>Start the download</button>
      },
    }))
    vi.spyOn(console, 'error').mockImplementation(() => {}) // React logs the error
    try {
      const FreshListPage = (await import('./ListPage.tsx')).default
      // The fresh page has its own mock of saveImage.
      const { saveImage: freshSaveImage } = await import('../shared/saveImage.ts')
      let end!: (result: 'failed') => void
      vi.mocked(freshSaveImage).mockReturnValue(new Promise((resolve) => (end = resolve)))
      fetchMock.mockResolvedValueOnce(json(200, [record('abc', 'river.tif'), record('def', 'city.tif')]))
      const user = userEvent.setup()
      render(<FreshListPage />)
      await user.click(await screen.findByRole('link', { name: 'river.tif' }))
      await user.click(await screen.findByRole('button', { name: 'Start the download' }))
      await user.click(screen.getByRole('link', { name: 'city.tif' }))
      expect(await screen.findByRole('alert')).toHaveTextContent(
        'The image could not be opened. Reload the page to try again.',
      )

      await act(async () => end('failed'))

      expect(
        screen.getByText('river.tif could not be downloaded. Please try again.'),
      ).toHaveRole('alert')

      const refused = deferred()
      fetchMock.mockReturnValueOnce(refused.promise)
      await user.upload(fileInput(), tiff('new.tif'))
      await user.click(uploadButton())
      await act(async () => refused.resolve(json(422, { error: 'Bad file.' })))

      expect(screen.getByText('new.tif could not be uploaded. Bad file.')).toHaveRole('alert')
    } finally {
      vi.doUnmock('../image/ImageDialog.tsx')
      vi.resetModules()
    }
  })

  it.each(['ctrlKey', 'metaKey', 'shiftKey'])('leaves a click with %s to the browser', async (key) => {
    showPage([record('abc', 'river.tif')])
    const link = await screen.findByRole('link')
    const click = createEvent.click(link, { [key]: true })
    // jsdom cannot open a link.
    window.addEventListener('click', (e) => e.preventDefault(), { once: true })
    let stopped = true
    document.addEventListener('click', (e) => (stopped = e.defaultPrevented), { once: true })
    fireEvent(link, click)
    expect(stopped).toBe(false)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})

describe('upload', () => {
  it('cannot start without a file', async () => {
    showPage()
    await screen.findByText(emptyText)
    expect(uploadButton()).toBeDisabled()
    expect(fileInput()).toHaveAttribute('accept', '.tif,.tiff')
  })

  it('waits, sends once, and puts the new image first', async () => {
    const user = showPage([record('1', 'old.tif')])
    await screen.findByText('old.tif')
    const answer = deferred()
    fetchMock.mockReturnValueOnce(answer.promise)

    const file = tiff('new.tif')
    await user.upload(fileInput(), file)
    await user.click(uploadButton())

    expect(uploadButton()).toBeDisabled()
    expect(uploadButton()).toHaveTextContent('Uploading…')
    await user.click(uploadButton())
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config', 'POST /api/images'])
    const body = fetchMock.mock.calls[2][1]?.body as FormData
    expect((body.get('file') as File).name).toBe('new.tif')

    answer.resolve(json(201, record('2', 'new.tif')))
    await screen.findByText('new.tif')
    expect(screen.getAllByRole('img').map((i) => i.getAttribute('alt'))).toEqual(['new.tif', 'old.tif'])
    expect(fileInput().files).toHaveLength(0)
    expect(uploadButton()).toHaveTextContent('Upload')
    expect(uploadButton()).toBeDisabled()
    expect(requests()).toHaveLength(3) // no reload of the list
  })

  it('shows the progress while it sends, then that the server works', async () => {
    const user = showPage()
    await screen.findByText(emptyText)
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument()
    const answer = deferred()
    fetchMock.mockReturnValueOnce(answer.promise)
    await user.upload(fileInput(), sized(2_000_000_000))
    await user.click(uploadButton())

    const bar = screen.getByRole('progressbar', { name: 'Upload progress' })
    expect(bar).toHaveAttribute('value', '0')
    expect(screen.getByText('0% (0 B of 2000.0 MB)')).toBeInTheDocument()

    lastUpload.progress(1, 4)
    expect(bar).toHaveAttribute('value', '0.25')
    expect(screen.getByText('25% (500.0 MB of 2000.0 MB)')).toBeInTheDocument()

    // Not 100% before everything is sent.
    lastUpload.progress(999, 1000)
    expect(screen.getByText('99% (1998.0 MB of 2000.0 MB)')).toBeInTheDocument()

    // A bar without a value moves, but shows no part.
    lastUpload.progress(4, 4)
    expect(bar).not.toHaveAttribute('value')
    expect(screen.getByText('Upload complete. The server is making the pictures…')).toBeInTheDocument()

    answer.resolve(json(201, record('2', 'new.tif')))
    await screen.findByText('new.tif')
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument()
  })

  it('removes the progress after a failure, and starts again at 0', async () => {
    const user = showPage()
    await screen.findByText(emptyText)
    const answer = deferred()
    fetchMock.mockReturnValueOnce(answer.promise)
    await user.upload(fileInput(), tiff())
    await user.click(uploadButton())
    lastUpload.progress(1, 2)
    answer.resolve(json(422, { error: 'Bad file.' }))
    await formAlert()
    expect(screen.queryByRole('progressbar')).not.toBeInTheDocument()

    fetchMock.mockReturnValueOnce(deferred().promise)
    await user.click(uploadButton())
    expect(screen.getByRole('progressbar')).toHaveAttribute('value', '0')
  })

  it('keeps a new image when the list arrives after the upload', async () => {
    const list = deferred()
    fetchMock.mockReturnValueOnce(list.promise)
    const user = userEvent.setup()
    render(<ListPage />)
    fetchMock.mockResolvedValueOnce(json(201, record('2', 'new.tif')))
    await user.upload(fileInput(), tiff('new.tif'))
    await user.click(uploadButton())
    await screen.findByText('new.tif')

    list.resolve(json(200, [record('1', 'old.tif')]))
    await screen.findByText('old.tif')
    expect(screen.getAllByRole('img').map((i) => i.getAttribute('alt'))).toEqual(['new.tif', 'old.tif'])
  })

  it('shows a new image once when the list already has it', async () => {
    const list = deferred()
    const upload = deferred()
    fetchMock.mockReturnValueOnce(list.promise)
    const user = userEvent.setup()
    render(<ListPage />)
    fetchMock.mockReturnValueOnce(upload.promise)
    await user.upload(fileInput(), tiff('new.tif'))
    await user.click(uploadButton())

    // The server saves the record before it answers the upload.
    list.resolve(json(200, [record('2', 'new.tif'), record('1', 'old.tif')]))
    await screen.findByText('old.tif')
    upload.resolve(json(201, record('2', 'new.tif')))
    await waitFor(() => expect(uploadButton()).toHaveTextContent(/^Upload$/))
    expect(screen.getAllByRole('img').map((i) => i.getAttribute('alt'))).toEqual(['new.tif', 'old.tif'])
  })

  // A file that has changed on disk also fails like this. The browser reports
  // the same path as a new choice only when the input is empty.
  it('lets the same file be chosen again after a failed request', async () => {
    const user = showPage()
    await screen.findByText(emptyText)
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    await user.upload(fileInput(), tiff())
    await user.click(uploadButton())

    expect(await formAlert()).toHaveTextContent(
      `${notSentText} If the file has changed, choose it again.`,
    )
    expect(fileInput().files).toHaveLength(0)
    // The chosen file stays, for a new try when the server was the problem.
    expect(screen.getByText('a.tif (4 B)')).toBeInTheDocument()
    expect(uploadButton()).toBeEnabled()
  })

  it("shows the server's message and works again", async () => {
    const user = showPage()
    await screen.findByText(emptyText)
    const message = 'This file is not a readable GeoTIFF or TIFF.'
    fetchMock.mockResolvedValueOnce(json(422, { error: message }))

    await user.upload(fileInput(), tiff())
    await user.click(uploadButton())

    expect(await formAlert()).toHaveTextContent(message)
    expect(uploadButton()).toBeEnabled()
  })

  it.each([
    ['the request fails without an answer', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the answer has no message', () => Promise.resolve(new Response('Bad Gateway', { status: 502 }))],
    ['the answer is not a record', () => Promise.resolve(new Response('<html>', { status: 200 }))],
  ])('says that the upload did not finish when %s', async (_, answer) => {
    const user = showPage()
    await screen.findByText(emptyText)
    fetchMock.mockImplementationOnce(answer)

    await user.upload(fileInput(), tiff())
    await user.click(uploadButton())

    expect(await formAlert()).toHaveTextContent(notSentText)
    expect(uploadButton()).toBeEnabled()
  })

  const sized = (size: number) => {
    const file = tiff()
    Object.defineProperty(file, 'size', { value: size })
    return file
  }

  it.each([
    ['a wrong name', () => new File(['data'], 'photo.png'), 'Choose a .tif or .tiff file.'],
    ['an empty file', () => new File([], 'a.tif'), 'This file is empty.'],
    ['a file over the limit', () => sized(maxFileBytes + 1), 'The file is too large. The limit is 5000 MB.'],
  ])('does not send %s', async (_, makeFile, message) => {
    const user = showPage()
    await screen.findByText(emptyText)

    await user.upload(fileInput(), makeFile())
    await user.click(uploadButton())

    expect(screen.getByRole('alert')).toHaveTextContent(message)
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config'])

    await user.upload(fileInput(), tiff())
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it.each([
    ['A.TIF', () => tiff('A.TIF')],
    ['a.tiff', () => tiff('a.tiff')],
    ['a file of exactly the limit', () => sized(maxFileBytes)],
  ])('sends %s', async (_, makeFile) => {
    const user = showPage()
    await screen.findByText(emptyText)
    fetchMock.mockResolvedValueOnce(json(201, record('2', 'sent.tif')))

    await user.upload(fileInput(), makeFile())
    await user.click(uploadButton())

    expect(await screen.findByText('sent.tif')).toBeInTheDocument()
  })
})

describe('the largest file', () => {
  const sized = (size: number) => {
    const file = new File(['data'], 'a.tif', { type: 'image/tiff' })
    Object.defineProperty(file, 'size', { value: size })
    return file
  }
  const label = () => document.querySelector('label[for="file"]')

  it('comes from the server', async () => {
    fetchMock.mockImplementation(async (url) =>
      url === '/api/config' ? config(12_000_000) : json(200, []),
    )
    const user = userEvent.setup()
    render(<ListPage />)
    await waitFor(() => expect(label()).toHaveTextContent('GeoTIFF file (.tif or .tiff, up to 12 MB)'))

    await user.upload(fileInput(), sized(12_000_001))
    await user.click(uploadButton())

    expect(screen.getByRole('alert')).toHaveTextContent('The file is too large. The limit is 12 MB.')
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config'])
  })

  it.each([
    ['the answer is not here yet', () => new Promise<Response>(() => {})],
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the server answers with an error', () => Promise.resolve(json(500, { error: 'x' }))],
    ['the answer has no limit', () => Promise.resolve(json(200, {}))],
  ])('is not shown or checked when %s', async (_, answer) => {
    fetchMock.mockImplementation(async (url, init) => {
      if (url === '/api/config') return answer()
      return init?.method === 'POST' ? json(201, record('2', 'sent.tif')) : json(200, [])
    })
    const user = userEvent.setup()
    render(<ListPage />)
    await screen.findByText(emptyText)
    expect(label()).toHaveTextContent(/^GeoTIFF file \(\.tif or \.tiff\)$/)

    await user.upload(fileInput(), sized(9_000_000_000_000))
    await user.click(uploadButton())

    // The server checks the size.
    expect(await screen.findByText('sent.tif')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})

describe('delete', () => {
  async function clickDelete(confirmed: boolean, answer?: () => Promise<Response>) {
    const user = showPage([record('abc', 'river.tif')])
    await screen.findByText('river.tif')
    const confirm = vi.fn(() => confirmed)
    vi.stubGlobal('confirm', confirm)
    if (answer) fetchMock.mockImplementationOnce(answer)
    await user.click(screen.getByRole('button', { name: 'Delete river.tif' }))
    expect(confirm).toHaveBeenCalledExactlyOnceWith(removeQuestion)
  }

  it.each([
    ['the server hides it', () => Promise.resolve(new Response(null, { status: 204 }))],
    ['it is already hidden', () => Promise.resolve(json(404, { error: 'Image not found.' }))],
  ])('removes the image when %s', async (_, answer) => {
    await clickDelete(true, answer)

    expect(await screen.findByText(emptyText)).toBeInTheDocument()
    expect(screen.queryByText('river.tif')).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config', 'DELETE /api/images/abc'])
  })

  it('does nothing when the user says no', async () => {
    await clickDelete(false)

    expect(screen.getByText('river.tif')).toBeInTheDocument()
    expect(requests()).toEqual(['GET /api/images', 'GET /api/config'])
  })

  it.each([
    ['the server answers with an error', () => Promise.resolve(json(500, { error: 'x' }))],
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
  ])('keeps the image when %s', async (_, answer) => {
    await clickDelete(true, answer)

    // At the top of the page, and as a toast: the user can be far down.
    expect(await screen.findByText(removeFailedText)).toHaveRole('alert')
    expect(screen.getByText('river.tif could not be removed. Please try again.')).toHaveRole('alert')
    expect(screen.getByText('river.tif')).toBeInTheDocument()
  })
})

describe('the viewer and the list', () => {
  // With the viewer of river.tif open.
  async function open() {
    const user = showPage([record('abc', 'river.tif'), record('def', 'city.tif')])
    await user.click(await screen.findByRole('link', { name: 'river.tif' }))
    await screen.findByRole('dialog')
    await screen.findByText('No CRS detected', { selector: '.note' })
    return user
  }

  const viewer = () => within(screen.getByRole('dialog'))
  // Also while the tab Images is shown.
  const layerNames = () =>
    viewer()
      .queryAllByRole('checkbox', { hidden: true })
      .map((box) => box.getAttribute('aria-label'))
  const drop = (...files: File[]) =>
    fireEvent.drop(viewer().getByRole('tablist'), { dataTransfer: { types: ['Files'], files } })
  const card = (name: string) => screen.queryByRole('link', { name })

  // An upload that ends when the test says so.
  function slowUpload() {
    const answer = deferred()
    fetchMock.mockReturnValueOnce(answer.promise)
    return () => act(async () => answer.resolve(json(201, record('2', 'new.tif'))))
  }

  it('makes a dropped file the top layer and a card of the list', async () => {
    await open()
    const end = slowUpload()

    drop(tiff('new.tif'))
    expect(viewer().getByRole('progressbar')).toBeInTheDocument()
    await end()

    expect(layerNames()).toEqual(['Show new.tif', 'Show river.tif'])
    expect(card('new.tif')).toBeInTheDocument()
  })

  it('refuses a file during an upload', async () => {
    await open()
    const end = slowUpload()
    drop(tiff('new.tif'))

    drop(tiff('other.tif'))

    expect(viewer().getByRole('alert')).toHaveTextContent('Wait until the running upload is finished.')
    await end()
    expect(requests().filter((request) => request.startsWith('POST'))).toHaveLength(1)
  })

  it('still says "Saving…" after the viewer is closed and opened again', async () => {
    const user = await open()
    vi.mocked(saveImage).mockReturnValue(new Promise(() => {}))
    const download = () => viewer().getByRole('button', { name: 'Download river.tif' })
    await user.click(viewer().getByRole('tab', { name: 'Images' }))
    await user.click(download())

    await user.click(screen.getByRole('button', { name: 'Close' }))
    await user.click(screen.getByRole('link', { name: 'river.tif' }))
    await user.click(viewer().getByRole('tab', { name: 'Images' }))

    expect(download()).toBeDisabled()
    expect(download()).toHaveAttribute('aria-busy', 'true')
    expect(saveImage).toHaveBeenCalledTimes(1)
  })

  it('goes on with an upload after the viewer is closed', async () => {
    const user = await open()
    const end = slowUpload()
    drop(tiff('new.tif'))

    await user.click(screen.getByRole('button', { name: 'Close' }))
    await end()

    expect(card('new.tif')).toBeInTheDocument()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('adds no layer to a viewer that was opened during the upload', async () => {
    const user = await open()
    const end = slowUpload()
    drop(tiff('new.tif'))
    await user.click(screen.getByRole('button', { name: 'Close' }))
    await user.click(screen.getByRole('link', { name: 'city.tif' }))

    await end()

    expect(layerNames()).toEqual(['Show city.tif'])
    await user.click(viewer().getByRole('tab', { name: 'Images' }))
    expect(viewer().getByRole('button', { name: 'Add new.tif to the layers' })).toBeInTheDocument()
  })

  it('makes no layer of an upload from the form of the list', async () => {
    const user = showPage([record('abc', 'river.tif')])
    await screen.findByText('river.tif')
    const end = slowUpload()
    await user.upload(fileInput(), tiff('new.tif'))
    await user.click(uploadButton())
    await user.click(screen.getByRole('link', { name: 'river.tif' }))
    await screen.findByRole('dialog')

    await end()

    expect(layerNames()).toEqual(['Show river.tif'])
  })

  const title = () => screen.getByRole('heading', { name: 'GeoTIFF Viewer' })

  async function deleteInViewer(user: ReturnType<typeof userEvent.setup>, name: string) {
    vi.stubGlobal('confirm', () => true)
    await user.click(viewer().getByRole('tab', { name: 'Images' }))
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }))
    await user.click(viewer().getByRole('button', { name: `Delete ${name}` }))
  }

  // Its card is gone, so the browser cannot give the focus back.
  it('focuses the heading after closing the viewer of a deleted image', async () => {
    const user = await open()
    await deleteInViewer(user, 'river.tif')

    await user.click(screen.getByRole('button', { name: 'Close' }))

    expect(title()).toHaveFocus()
    expect(title()).toHaveAttribute('tabindex', '-1')
  })

  it('leaves the focus to the browser when the clicked image is still there', async () => {
    const user = await open()
    await deleteInViewer(user, 'city.tif')

    await user.click(screen.getByRole('button', { name: 'Close' }))

    expect(title()).not.toHaveFocus()
  })

  // The page is wider without its scroll bar, so the list can move.
  it('puts the list back at its scroll position after closing', async () => {
    const scrollTo = vi.fn()
    vi.stubGlobal('scrollTo', scrollTo)
    vi.stubGlobal('scrollY', 500)
    const user = await open()
    vi.stubGlobal('scrollY', 420)

    await user.click(screen.getByRole('button', { name: 'Close' }))

    expect(scrollTo).toHaveBeenCalledExactlyOnceWith(0, 500)
  })

  it('removes the layer and the card of an image that is deleted in the viewer', async () => {
    const user = await open()
    vi.stubGlobal('confirm', () => true)
    await user.click(viewer().getByRole('tab', { name: 'Images' }))
    await user.click(viewer().getByRole('button', { name: 'Add city.tif to the layers' }))
    expect(layerNames()).toEqual(['Show city.tif', 'Show river.tif'])
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }))

    await user.click(viewer().getByRole('button', { name: 'Delete city.tif' }))

    expect(layerNames()).toEqual(['Show river.tif'])
    expect(card('city.tif')).not.toBeInTheDocument()
    expect(card('river.tif')).toBeInTheDocument()
  })

  // A download that is started in the tab Images, and fails when the test says so.
  async function startDownload(user: ReturnType<typeof userEvent.setup>) {
    let end!: (result: 'failed') => void
    vi.mocked(saveImage).mockReturnValue(new Promise((resolve) => (end = resolve)))
    await user.click(viewer().getByRole('tab', { name: 'Images' }))
    await user.click(viewer().getByRole('button', { name: 'Download river.tif' }))
    return () => act(async () => end('failed'))
  }

  // An upload that the server refuses when the test says so.
  function failingUpload() {
    const answer = deferred()
    fetchMock.mockReturnValueOnce(answer.promise)
    return () => act(async () => answer.resolve(json(422, { error: 'Bad file.' })))
  }

  const downloadFailed = 'river.tif could not be downloaded. Please try again.'
  const uploadFailed = 'new.tif could not be uploaded. Bad file.'

  it('says that a download failed after the viewer is closed', async () => {
    const user = await open()
    const fail = await startDownload(user)
    await user.click(screen.getByRole('button', { name: 'Close' }))

    await fail()

    expect(screen.getByRole('alert')).toHaveTextContent(downloadFailed)
    await user.click(screen.getByRole('button', { name: 'Close the message for river.tif' }))
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows one toast for a failed download in the viewer', async () => {
    const user = await open()
    const fail = await startDownload(user)
    await user.click(viewer().getByRole('tab', { name: 'Layers' }))

    await fail()

    // Only what a screen reader can reach: the hidden tab Images has the same text.
    const alerts = screen.getAllByRole('alert')
    expect(alerts).toHaveLength(1)
    expect(alerts[0]).toHaveTextContent(downloadFailed)
    expect(screen.getByRole('dialog')).toContainElement(alerts[0])
  })

  // The toast is found by its button: the form says the reason too.
  const closeToasts = () => screen.queryAllByRole('button', { name: 'Close the message for new.tif' })

  async function failUploadOfTheForm(user: ReturnType<typeof userEvent.setup>) {
    const fail = failingUpload()
    await user.upload(fileInput(), tiff('new.tif'))
    await user.click(uploadButton())
    await fail()
  }

  it('shows an upload that failed after the viewer is closed', async () => {
    const user = await open()
    const fail = failingUpload()
    drop(tiff('new.tif'))
    await user.click(screen.getByRole('button', { name: 'Close' }))

    await fail()

    expect(closeToasts()).toHaveLength(1)
    expect(screen.getByText(uploadFailed)).toHaveRole('alert')
    expect(within(fileInput().closest('form')!).getByRole('alert')).toHaveTextContent('Bad file.')
  })

  it('shows a failed upload of the form as a toast', async () => {
    const user = showPage([record('abc', 'river.tif')])
    await screen.findByText('river.tif')

    await failUploadOfTheForm(user)

    expect(closeToasts()).toHaveLength(1)
    expect(screen.getByText(uploadFailed)).toHaveRole('alert')
  })

  it('keeps the toast when the viewer opens and closes', async () => {
    const user = showPage([record('abc', 'river.tif')])
    await screen.findByText('river.tif')
    await failUploadOfTheForm(user)

    await user.click(screen.getByRole('link', { name: 'river.tif' }))
    await screen.findByText('No CRS detected', { selector: '.note' })

    expect(closeToasts()).toHaveLength(1)
    expect(screen.getByRole('dialog')).toContainElement(screen.getByText(uploadFailed))

    await user.click(screen.getByRole('button', { name: 'Close' }))

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(closeToasts()).toHaveLength(1)
    expect(screen.getByText(uploadFailed)).toHaveRole('alert')
  })

  // The code of the dialog arrives only at the end.
  it('shows the toast while the viewer is loading', async () => {
    vi.resetModules()
    let arrive!: (module: { default: () => null }) => void
    const code = new Promise<{ default: () => null }>((resolve) => (arrive = resolve))
    vi.doMock('../image/ImageDialog.tsx', () => code)
    try {
      const FreshListPage = (await import('./ListPage.tsx')).default
      fetchMock.mockResolvedValueOnce(json(200, [record('abc', 'river.tif')]))
      const user = userEvent.setup()
      render(<FreshListPage />)
      await screen.findByText('river.tif')
      await failUploadOfTheForm(user)

      await user.click(screen.getByRole('link', { name: 'river.tif' }))

      expect(closeToasts()).toHaveLength(1)
      expect(screen.getByText(uploadFailed)).toHaveRole('alert')
    } finally {
      await act(async () => arrive({ default: () => null }))
      vi.doUnmock('../image/ImageDialog.tsx')
      vi.resetModules()
    }
  })

  it('shows a failed upload over the tab Layers', async () => {
    const user = await open()
    const fail = failingUpload()
    drop(tiff('new.tif'))
    await user.click(viewer().getByRole('tab', { name: 'Layers' }))

    await fail()

    expect(viewer().getByRole('alert')).toHaveTextContent(uploadFailed)
  })
})

describe('getImage', () => {
  it('returns the record of one image', async () => {
    fetchMock.mockResolvedValueOnce(json(200, record('abc', 'river.tif')))
    await expect(getImage('abc')).resolves.toEqual(record('abc', 'river.tif'))
    expect(requests()).toEqual(['GET /api/images/abc'])
  })

  it("throws an ApiError with the status and the server's message", async () => {
    fetchMock.mockResolvedValueOnce(json(404, { error: 'Image not found.' }))
    const error = await getImage('abc').catch((e: unknown) => e)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 404, message: 'Image not found.' })
  })
})
