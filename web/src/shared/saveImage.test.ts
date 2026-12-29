import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord } from './api.ts'
import { saveImage } from './saveImage.ts'

const image = { id: 'abc', original_name: 'river.tif' } as ImageRecord

let fetchMock: Mock<typeof fetch>

beforeEach(() => {
  fetchMock = vi.fn<typeof fetch>(async () => new Response('the original'))
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

// A "Save as" window that gives one file of the given size.
function stubPicker(size = 0) {
  const written: Uint8Array[] = []
  const sink = {
    write: vi.fn((chunk: Uint8Array) => void written.push(chunk)),
    close: vi.fn(),
    abort: vi.fn(),
  }
  const handle = {
    createWritable: vi.fn(async () => new WritableStream<Uint8Array>(sink)),
    getFile: vi.fn(async () => ({ size })),
    remove: vi.fn(async () => {}),
  }
  const picker = vi.fn(async (_options: { suggestedName: string }) => handle)
  vi.stubGlobal('showSaveFilePicker', picker)
  return { picker, handle, sink, text: () => new Blob(written as BlobPart[]).text() }
}

describe('with the "Save as" window', () => {
  it('asks before any request, and writes the original as a stream', async () => {
    const { picker, sink, handle, text } = stubPicker()

    const result = saveImage(image)
    // At once: the browser opens the window only directly after a click.
    expect(picker).toHaveBeenCalledExactlyOnceWith({ suggestedName: 'river.tif' })
    expect(fetchMock).not.toHaveBeenCalled()

    await expect(result).resolves.toBe('saved')
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/api/images/abc/file')
    await expect(text()).resolves.toBe('the original')
    expect(sink.close).toHaveBeenCalled()
    expect(sink.abort).not.toHaveBeenCalled()
    expect(handle.remove).not.toHaveBeenCalled()
  })

  it('does nothing when the user cancels', async () => {
    const { picker } = stubPicker()
    picker.mockRejectedValueOnce(new DOMException('cancelled', 'AbortError'))
    await expect(saveImage(image)).resolves.toBe('cancelled')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('fails when the window cannot open', async () => {
    const { picker } = stubPicker()
    picker.mockRejectedValueOnce(new DOMException('not allowed', 'SecurityError'))
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(fetchMock).not.toHaveBeenCalled()
  })

  const broken = () =>
    new Response(
      new ReadableStream({
        start(controller) {
          controller.enqueue(new TextEncoder().encode('the ori'))
        },
        pull(controller) {
          controller.error(new TypeError('network error'))
        },
      }),
    )
  const failures: [string, () => Promise<Response>][] = [
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the server answers with an error', () => Promise.resolve(new Response('{}', { status: 404 }))],
    ['the answer breaks in the middle', () => Promise.resolve(broken())],
  ]

  it.each(failures)('removes the new, empty file when %s', async (_, answer) => {
    const { sink, handle } = stubPicker(0)
    fetchMock.mockImplementationOnce(answer)
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(sink.abort).toHaveBeenCalled()
    expect(sink.close).not.toHaveBeenCalled()
    expect(handle.remove).toHaveBeenCalled()
  })

  it.each(failures)('never removes a file with content when %s', async (_, answer) => {
    const { sink, handle } = stubPicker(12)
    fetchMock.mockImplementationOnce(answer)
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(sink.abort).toHaveBeenCalled()
    expect(sink.close).not.toHaveBeenCalled()
    expect(handle.remove).not.toHaveBeenCalled()
  })

  it('keeps the file when its size cannot be read', async () => {
    const { handle } = stubPicker()
    handle.getFile.mockRejectedValueOnce(new DOMException('gone', 'NotFoundError'))
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(handle.remove).not.toHaveBeenCalled()
  })
})

describe('without the "Save as" window', () => {
  it('starts a normal download with a temporary link', async () => {
    const clicked: { href: string | null; download: string | null }[] = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      clicked.push({ href: this.getAttribute('href'), download: this.getAttribute('download') })
    })
    await expect(saveImage(image)).resolves.toBe('started')
    expect(clicked).toEqual([{ href: '/api/images/abc/file', download: 'river.tif' }])
    expect(document.querySelector('a')).toBeNull()
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
