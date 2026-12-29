import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord } from './api.ts'
import { saveImage } from './saveImage.ts'

const image = { id: 'abc', original_name: 'river.tif' } as ImageRecord

// The answers to the check (HEAD) and to the download (GET).
let headAnswer: (signal?: AbortSignal | null) => Promise<Response>
let getAnswer: (signal?: AbortSignal | null) => Promise<Response>
let fetchMock: Mock<typeof fetch>

const file = '/api/images/abc/file'
const requests = () => fetchMock.mock.calls.map(([url, init]) => `${init?.method ?? 'GET'} ${String(url)}`)

beforeEach(() => {
  headAnswer = async () => new Response(null)
  getAnswer = async () => new Response('the original')
  fetchMock = vi.fn<typeof fetch>((_url, init) =>
    (init?.method === 'HEAD' ? headAnswer : getAnswer)(init?.signal),
  )
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.useRealTimers()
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
  // A body that gives its second part only when the test asks for it.
  function slowAnswer() {
    let body!: ReadableStreamDefaultController<Uint8Array>
    const part = (text: string) => body.enqueue(new TextEncoder().encode(text))
    const finish = () => {
      part('ginal')
      body.close()
    }
    const answer = async (signal?: AbortSignal | null) => {
      const stream = new ReadableStream<Uint8Array>({
        start(controller) {
          body = controller
          part('the ori')
        },
      })
      // As fetch does: an abort also breaks the body.
      signal?.addEventListener('abort', () => body.error(signal.reason))
      return new Response(stream)
    }
    return { answer, finish }
  }

  it('checks the file, then asks, then writes the original', async () => {
    const { picker, sink, handle, text } = stubPicker()

    await expect(saveImage(image)).resolves.toBe('saved')
    expect(picker).toHaveBeenCalledExactlyOnceWith({ suggestedName: 'river.tif' })
    expect(requests()).toEqual([`HEAD ${file}`, `GET ${file}`])
    const [check, download] = fetchMock.mock.invocationCallOrder
    expect(check).toBeLessThan(picker.mock.invocationCallOrder[0])
    expect(picker.mock.invocationCallOrder[0]).toBeLessThan(download)
    await expect(text()).resolves.toBe('the original')
    expect(sink.close).toHaveBeenCalled()
    expect(sink.abort).not.toHaveBeenCalled()
    expect(handle.remove).not.toHaveBeenCalled()
  })

  it('writes each part as it arrives', async () => {
    const { sink, text } = stubPicker()
    const { answer, finish } = slowAnswer()
    getAnswer = answer

    const result = saveImage(image)
    await vi.waitFor(() => expect(sink.write).toHaveBeenCalledTimes(1))
    finish()
    await expect(result).resolves.toBe('saved')
    await expect(text()).resolves.toBe('the original')
  })

  it.each<[string, () => Promise<Response>]>([
    ['the request fails', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the server answers with an error', () => Promise.resolve(new Response(null, { status: 404 }))],
  ])('opens no window when the check fails: %s', async (_, answer) => {
    const { picker } = stubPicker()
    headAnswer = answer
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(picker).not.toHaveBeenCalled()
    expect(requests()).toEqual([`HEAD ${file}`])
  })

  it('opens no window when the check has no answer after 4 seconds', async () => {
    vi.useFakeTimers()
    const { picker } = stubPicker()
    headAnswer = (signal) =>
      new Promise((_, reject) => signal?.addEventListener('abort', () => reject(signal.reason)))
    let result: string | undefined
    void saveImage(image).then((r) => (result = r))

    await vi.advanceTimersByTimeAsync(3999)
    expect(result).toBeUndefined()
    await vi.advanceTimersByTimeAsync(1)
    expect(result).toBe('failed')
    expect(picker).not.toHaveBeenCalled()
  })

  it('does not stop a long download with the time limit of the check', async () => {
    vi.useFakeTimers()
    const { sink } = stubPicker()
    const { answer, finish } = slowAnswer()
    getAnswer = answer

    const result = saveImage(image)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(sink.write).toHaveBeenCalledTimes(1)
    finish()
    await expect(result).resolves.toBe('saved')
    // No other limit either, for example AbortSignal.timeout, which the fake
    // clock does not move.
    expect(fetchMock.mock.calls[1][1]?.signal).toBeUndefined()
  })

  it('does not download when the user cancels', async () => {
    const { picker } = stubPicker()
    picker.mockRejectedValueOnce(new DOMException('cancelled', 'AbortError'))
    await expect(saveImage(image)).resolves.toBe('cancelled')
    expect(requests()).toEqual([`HEAD ${file}`])
  })

  // For example when the click is too long ago.
  it('fails when the browser refuses the window', async () => {
    const { picker } = stubPicker()
    picker.mockRejectedValueOnce(new DOMException('not allowed', 'SecurityError'))
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(requests()).toEqual([`HEAD ${file}`])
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
    getAnswer = answer
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(sink.abort).toHaveBeenCalled()
    expect(sink.close).not.toHaveBeenCalled()
    expect(handle.remove).toHaveBeenCalled()
  })

  it.each(failures)('never removes a file with content when %s', async (_, answer) => {
    const { sink, handle } = stubPicker(12)
    getAnswer = answer
    await expect(saveImage(image)).resolves.toBe('failed')
    expect(sink.abort).toHaveBeenCalled()
    expect(sink.close).not.toHaveBeenCalled()
    expect(handle.remove).not.toHaveBeenCalled()
  })

  it('keeps the file when its size cannot be read', async () => {
    const { handle } = stubPicker()
    handle.getFile.mockRejectedValueOnce(new DOMException('gone', 'NotFoundError'))
    getAnswer = () => Promise.reject(new TypeError('Failed to fetch'))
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
