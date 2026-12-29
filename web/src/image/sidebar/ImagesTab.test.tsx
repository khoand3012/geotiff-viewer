import '@testing-library/jest-dom/vitest'
import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ImageRecord } from '../../shared/api.ts'
import { saveImage } from '../../shared/saveImage.ts'
import { useDownloads } from '../../shared/useDownloads.ts'
import type { Images } from '../../shared/useImages.ts'
import ImagesTab from './ImagesTab.tsx'

vi.mock('../../shared/saveImage.ts', () => ({ saveImage: vi.fn() }))

const emptyText = 'No images yet. Upload a GeoTIFF to start.'
const loadFailedText = 'The images could not be loaded. Is the server running?'
const removeFailedText = 'The image could not be removed. Please try again.'
const failedText = (name: string) => `${name} could not be downloaded. Please try again.`

function record(id: string): ImageRecord {
  return {
    id,
    original_name: `${id}.tif`,
    uploaded_at: '2026-12-25T08:30:15Z',
    file_size: 1000,
    width: 480,
    height: 480,
    band_count: 1,
    band_names: [],
    data_type: 'uint8',
    nodata: null,
    crs: null,
    pixel_size: null,
    bands_assumed: false,
  }
}

function fakeImages(more: Partial<Images> = {}): Images {
  return {
    images: [record('new'), record('old')],
    loaded: true,
    loadFailed: false,
    maxFileBytes: 5_000_000_000,
    upload: null,
    uploadMessage: null,
    startUpload: vi.fn(async () => null),
    setUploadMessage: vi.fn(),
    removeFailed: false,
    remove: vi.fn(async () => true),
    downloads: new Map(),
    download: vi.fn(),
    failures: [],
    dismissFailure: vi.fn(),
    dismissFailures: vi.fn(),
    ...more,
  }
}

const onAdd = vi.fn()
const onFiles = vi.fn()
const onRemoved = vi.fn()

// With the real downloads, so that their tests check the whole way.
function Tab({ images }: { images: Images }) {
  const { downloads, download } = useDownloads()
  return (
    <ImagesTab
      images={{ ...images, downloads, download }}
      onAdd={onAdd}
      onFiles={onFiles}
      onRemoved={onRemoved}
    />
  )
}

function show(more: Partial<Images> = {}) {
  const images = fakeImages(more)
  const user = userEvent.setup({ applyAccept: false })
  const tab = (images: Images) => <Tab images={images} />
  const view = render(tab(images))
  const change = (part: Partial<Images>) => view.rerender(tab({ ...images, ...part }))
  return { user, images, view, change }
}

const uploadButton = () => screen.getByRole('button', { name: 'Upload a GeoTIFF' })
const fileInput = () => document.querySelector<HTMLInputElement>('input[type="file"]')!
const download = (name: string) => screen.getByRole('button', { name: `Download ${name}` })

// A download that ends when the test says so.
function slowSave() {
  let end!: (result: Awaited<ReturnType<typeof saveImage>>) => void
  vi.mocked(saveImage).mockReturnValueOnce(new Promise((resolve) => (end = resolve)))
  return (result: Parameters<typeof end>[0]) => act(async () => end(result))
}

// jsdom has no scrollIntoView.
const scrollIntoView = vi.fn()

beforeEach(() => {
  Element.prototype.scrollIntoView = scrollIntoView
  vi.mocked(saveImage).mockReset()
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

describe('the upload button', () => {
  it('opens the file chooser', async () => {
    const { user } = show()
    const click = vi.spyOn(fileInput(), 'click')

    await user.click(uploadButton())

    expect(click).toHaveBeenCalledTimes(1)
    expect(fileInput()).toHaveAttribute('accept', '.tif,.tiff')
    expect(fileInput()).not.toBeVisible()
  })

  it('passes a chosen file on at once, also the same file again', async () => {
    const { user } = show()
    const file = new File(['data'], 'a.tif')

    await user.upload(fileInput(), file)
    expect(onFiles).toHaveBeenCalledExactlyOnceWith([file])
    // Empty again: only then does the browser report the same file once more.
    expect(fileInput().files).toHaveLength(0)

    await user.upload(fileInput(), file)
    expect(onFiles).toHaveBeenCalledTimes(2)
  })

  it('does nothing when no file is chosen', () => {
    show()
    fireEvent.change(fileInput(), { target: { files: [] } })
    expect(onFiles).not.toHaveBeenCalled()
  })

  it('shows the limit, when it is known', () => {
    const { change } = show()
    expect(screen.getByText('GeoTIFF file (.tif or .tiff, up to 5000 MB)')).toBeInTheDocument()
    change({ maxFileBytes: null })
    expect(screen.getByText('GeoTIFF file (.tif or .tiff)')).toBeInTheDocument()
  })

  it('waits during an upload, and shows its name and progress', () => {
    const file = new File(['data'], 'big.tif')
    show({ upload: { file, sent: 0.5 } })

    expect(uploadButton()).toBeDisabled()
    expect(screen.getByText('big.tif')).toBeInTheDocument()
    expect(screen.getByRole('progressbar', { name: 'Upload progress' })).toHaveAttribute('value', '0.5')
  })

  it('shows the message of the upload', () => {
    show({ uploadMessage: 'This file is empty.' })
    expect(screen.getByRole('alert')).toHaveTextContent('This file is empty.')
  })
})

describe('the rows', () => {
  it('has one for each image, in the given order, with a thumbnail', () => {
    show()
    const rows = screen.getAllByRole('listitem')

    expect(rows).toHaveLength(2)
    expect(within(rows[0]).getByText('new.tif')).toBeInTheDocument()
    expect(within(rows[1]).getByText('old.tif')).toBeInTheDocument()
    const thumbnail = rows[0].querySelector('img')!
    expect(thumbnail).toHaveAttribute('src', '/api/images/new/thumbnail')
    // A dragged picture counts as a file: a drop would upload the thumbnail.
    expect(thumbnail).toHaveAttribute('draggable', 'false')
  })

  it('adds an image to the layers only with its own button', async () => {
    const { user, images } = show()
    const row = screen.getAllByRole('listitem')[1]

    await user.click(row.querySelector('img')!)
    await user.click(within(row).getByText('old.tif'))
    await user.click(row)
    expect(onAdd).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Add old.tif to the layers' }))
    expect(onAdd).toHaveBeenCalledExactlyOnceWith(images.images[1])
  })

  it('has the buttons add, download and delete, in this order, as icons with a tooltip', async () => {
    const { user } = show()
    const buttons = within(screen.getAllByRole('listitem')[0]).getAllByRole('button')

    expect(buttons.map((button) => button.getAttribute('aria-label'))).toEqual([
      'Add new.tif to the layers',
      'Download new.tif',
      'Delete new.tif',
    ])
    for (const [i, text] of ['Add to the layers', 'Download', 'Delete'].entries()) {
      expect(buttons[i]).toHaveTextContent('')
      expect(buttons[i].querySelector('svg')).not.toBeNull()
      await user.hover(buttons[i])
      expect(document.querySelector('[data-tooltip]')).toHaveTextContent(text)
    }
  })

  it('says so when there are no images', () => {
    const { change } = show({ images: [], loaded: false })
    expect(screen.queryByText(emptyText)).not.toBeInTheDocument()
    change({ loaded: true })
    expect(screen.getByText(emptyText)).toBeInTheDocument()
  })

  it('says so when the list could not be loaded', () => {
    show({ images: [], loaded: false, loadFailed: true })
    expect(screen.getByRole('alert')).toHaveTextContent(loadFailedText)
  })
})

describe('Download', () => {
  it('starts in the click itself, and says that it saves', async () => {
    const end = slowSave()
    const { images } = show()

    fireEvent.click(download('new.tif'))
    // Nothing may be awaited before: the browser allows the "Save as" window
    // only for some seconds after a click.
    expect(saveImage).toHaveBeenCalledExactlyOnceWith(images.images[0])
    expect(download('new.tif')).toBeDisabled()
    expect(download('new.tif')).toHaveAttribute('aria-busy', 'true')
    expect(download('old.tif')).toBeEnabled()

    await end('saved')
    expect(download('new.tif')).toBeEnabled()
    expect(download('new.tif')).toHaveAttribute('aria-busy', 'false')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it.each(['cancelled', 'started'] as const)('has no message after "%s"', async (result) => {
    vi.mocked(saveImage).mockResolvedValueOnce(result)
    const { user } = show()

    await user.click(download('new.tif'))

    expect(download('new.tif')).toBeEnabled()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('keeps the state and the message of each image apart', async () => {
    const endNew = slowSave()
    const endOld = slowSave()
    const { user } = show()
    await user.click(download('new.tif'))
    await user.click(download('old.tif'))

    await endOld('failed')

    const [first, second] = screen.getAllByRole('listitem')
    expect(within(second).getByRole('alert')).toHaveTextContent(failedText('old.tif'))
    expect(within(first).queryByRole('alert')).not.toBeInTheDocument()
    expect(download('new.tif')).toHaveAttribute('aria-busy', 'true')

    await endNew('saved')
    expect(screen.getAllByRole('alert')).toHaveLength(1)
  })

  it('removes the message at the next try', async () => {
    vi.mocked(saveImage).mockResolvedValueOnce('failed')
    const { user } = show()
    await user.click(download('new.tif'))
    expect(screen.getByRole('alert')).toHaveTextContent(failedText('new.tif'))

    slowSave()
    await user.click(download('new.tif'))

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('shows nothing when the image is deleted while it is saved', async () => {
    const end = slowSave()
    const { user, images, change } = show()
    await user.click(download('new.tif'))

    change({ images: [images.images[1]] })
    await end('failed')

    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(download('old.tif')).toBeEnabled()
  })
})

describe('Delete', () => {
  it('tells that the image is gone', async () => {
    const { user, images } = show()

    await user.click(screen.getByRole('button', { name: 'Delete old.tif' }))

    expect(images.remove).toHaveBeenCalledExactlyOnceWith(images.images[1])
    expect(onRemoved).toHaveBeenCalledExactlyOnceWith(images.images[1])
  })

  it('tells nothing when the image stays', async () => {
    const { user, images } = show({ remove: vi.fn(async () => false) })

    await user.click(screen.getByRole('button', { name: 'Delete old.tif' }))

    expect(images.remove).toHaveBeenCalledTimes(1)
    expect(onRemoved).not.toHaveBeenCalled()
  })

  it('shows that an image could not be removed', () => {
    show({ removeFailed: true })
    expect(screen.getByRole('alert')).toHaveTextContent(removeFailedText)
  })

  // The message is at the top: the user can be far down in the list.
  it('scrolls to that message each time it appears', () => {
    const { change } = show()
    expect(scrollIntoView).not.toHaveBeenCalled()

    change({ removeFailed: true })
    expect(scrollIntoView).toHaveBeenCalledExactlyOnceWith({ block: 'nearest' })
    expect(scrollIntoView.mock.contexts[0]).toBe(screen.getByRole('alert'))

    // Another change, such as the progress of an upload, does not scroll again.
    change({ removeFailed: true, uploadMessage: 'x' })
    expect(scrollIntoView).toHaveBeenCalledTimes(1)

    // The next delete removes the message first, and can fail again.
    change({ removeFailed: false })
    change({ removeFailed: true })
    expect(scrollIntoView).toHaveBeenCalledTimes(2)
  })
})
