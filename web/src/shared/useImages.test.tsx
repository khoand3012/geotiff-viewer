import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
import type { ImageRecord } from './api.ts'
import { useImages } from './useImages.ts'
import { saveImage } from './saveImage.ts'

vi.mock('./saveImage.ts', () => ({ saveImage: vi.fn() }))

const waitText = 'Wait until the running upload is finished.'

function record(id: string, name: string): ImageRecord {
  return {
    id,
    original_name: name,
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

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status })
const tiff = (name = 'a.tif') => new File(['data'], name)

// The uploads that were sent. A test answers them itself.
let uploads: FakeRequest[]
let fetchMock: Mock<typeof fetch>

class FakeRequest extends EventTarget {
  upload = new EventTarget()
  status = 0
  responseText = ''
  open() {}
  send() {
    uploads.push(this)
  }
  progress(loaded: number, total: number) {
    this.upload.dispatchEvent(new ProgressEvent('progress', { lengthComputable: true, loaded, total }))
  }
  answer(status: number, body: unknown) {
    this.status = status
    this.responseText = JSON.stringify(body)
    this.dispatchEvent(new Event('load'))
  }
}

beforeEach(() => {
  vi.mocked(saveImage).mockReset()
  uploads = []
  fetchMock = vi.fn<typeof fetch>(async (url) =>
    url === '/api/config' ? json(200, { max_file_bytes: 5_000_000 }) : json(200, [record('1', 'old.tif')]),
  )
  vi.stubGlobal('fetch', fetchMock)
  vi.stubGlobal('XMLHttpRequest', FakeRequest)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

async function start() {
  const { result } = renderHook(() => useImages())
  await waitFor(() => expect(result.current.loaded).toBe(true))
  await waitFor(() => expect(result.current.maxFileBytes).toBe(5_000_000))
  return result
}

describe('startUpload', () => {
  it('returns the record of a good upload and puts it first', async () => {
    const result = await start()
    const file = tiff('new.tif')
    let done!: Promise<ImageRecord | null>
    act(() => void (done = result.current.startUpload(file)))
    expect(result.current.upload).toEqual({ file, sent: 0 })

    act(() => uploads[0].progress(1, 4))
    expect(result.current.upload).toEqual({ file, sent: 0.25 })

    await act(async () => uploads[0].answer(201, record('2', 'new.tif')))
    await expect(done).resolves.toEqual(record('2', 'new.tif'))
    expect(result.current.images.map((i) => i.id)).toEqual(['2', '1'])
    expect(result.current.upload).toBeNull()
    expect(result.current.uploadMessage).toBeNull()
  })

  it('refuses a second upload in the same moment', async () => {
    const result = await start()
    let second!: Promise<ImageRecord | null>
    // One act: React has not rendered again between the two calls.
    act(() => {
      void result.current.startUpload(tiff('a.tif'))
      second = result.current.startUpload(tiff('b.tif'))
    })
    await expect(second).resolves.toBeNull()
    expect(uploads).toHaveLength(1)
    expect(result.current.uploadMessage).toBe(waitText)
    expect(result.current.upload?.file.name).toBe('a.tif')
  })

  it.each([
    [new File(['data'], 'photo.png'), 'Choose a .tif or .tiff file.'],
    [new File([], 'a.tif'), 'This file is empty.'],
    [new File([new Uint8Array(5_000_001)], 'a.tif'), 'The file is too large. The limit is 5 MB.'],
  ])('sends no wrong file', async (file, message) => {
    const result = await start()
    let done!: Promise<ImageRecord | null>
    act(() => void (done = result.current.startUpload(file)))
    await expect(done).resolves.toBeNull()
    expect(uploads).toHaveLength(0)
    expect(result.current.uploadMessage).toBe(message)
    expect(result.current.upload).toBeNull()
  })

  it('says why an upload failed, and a new upload clears the message', async () => {
    const result = await start()
    let done!: Promise<ImageRecord | null>
    act(() => void (done = result.current.startUpload(tiff())))
    await act(async () => uploads[0].answer(422, { error: 'Bad file.' }))
    await expect(done).resolves.toBeNull()
    expect(result.current.uploadMessage).toBe('Bad file.')
    expect(result.current.upload).toBeNull()

    act(() => void result.current.startUpload(tiff()))
    expect(result.current.uploadMessage).toBeNull()
    expect(uploads).toHaveLength(2)
  })

  it('takes back the wait message when the running upload succeeds', async () => {
    const result = await start()
    act(() => {
      void result.current.startUpload(tiff('a.tif'))
      void result.current.startUpload(tiff('b.tif'))
    })
    expect(result.current.uploadMessage).toBe(waitText)
    await act(async () => uploads[0].answer(201, record('2', 'a.tif')))
    expect(result.current.uploadMessage).toBeNull()
  })

  it("replaces the wait message with the running upload's own error", async () => {
    const result = await start()
    act(() => {
      void result.current.startUpload(tiff('a.tif'))
      void result.current.startUpload(tiff('b.tif'))
    })
    await act(async () => uploads[0].answer(422, { error: 'Bad file.' }))
    expect(result.current.uploadMessage).toBe('Bad file.')
  })

  it('keeps another message that was set during a good upload', async () => {
    const result = await start()
    act(() => void result.current.startUpload(tiff()))
    act(() => result.current.setUploadMessage('Drop one file.'))
    await act(async () => uploads[0].answer(201, record('2', 'a.tif')))
    expect(result.current.uploadMessage).toBe('Drop one file.')
  })
})

describe('remove', () => {
  async function remove(confirmed: boolean, status = 204) {
    const result = await start()
    const confirm = vi.fn(() => confirmed)
    vi.stubGlobal('confirm', confirm)
    fetchMock.mockResolvedValueOnce(new Response(null, { status }))
    let gone!: boolean
    await act(async () => void (gone = await result.current.remove(result.current.images[0])))
    expect(confirm).toHaveBeenCalledExactlyOnceWith(
      'Remove this image from the list? The file stays on the server.',
    )
    return { result, gone }
  }

  it('sends nothing when the user says no', async () => {
    const { result, gone } = await remove(false)
    expect(gone).toBe(false)
    expect(result.current.images).toHaveLength(1)
    expect(fetchMock).toHaveBeenCalledTimes(2) // the list and the settings
  })

  it.each([204, 404])('is true when the answer is %i', async (status) => {
    const { result, gone } = await remove(true, status)
    expect(gone).toBe(true)
    expect(result.current.images).toEqual([])
    expect(result.current.removeFailed).toBe(false)
    expect(fetchMock).toHaveBeenLastCalledWith('/api/images/1', { method: 'DELETE' })
  })

  it('ends the download of a deleted image, also when the save then fails', async () => {
    let end!: (result: 'failed') => void
    vi.mocked(saveImage).mockReturnValueOnce(new Promise((resolve) => (end = resolve)))
    const result = await start()
    act(() => void result.current.download(result.current.images[0]))
    expect(result.current.downloads.get('1')).toBe('saving')
    vi.stubGlobal('confirm', () => true)
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }))
    await act(async () => void (await result.current.remove(result.current.images[0])))

    await act(async () => end('failed'))

    expect(result.current.downloads.has('1')).toBe(false)
  })

  it('keeps the image and says so after a 500', async () => {
    const { result, gone } = await remove(true, 500)
    expect(gone).toBe(false)
    expect(result.current.images).toHaveLength(1)
    expect(result.current.removeFailed).toBe(true)
  })
})

describe('failures', () => {
  const uploadFailure = {
    kind: 'upload',
    id: '',
    name: 'a.tif',
    text: 'a.tif could not be uploaded. Bad file.',
  }
  const downloadFailure = {
    kind: 'download',
    id: '1',
    name: 'old.tif',
    text: 'old.tif could not be downloaded. Please try again.',
  }

  type Result = Awaited<ReturnType<typeof start>>

  async function failUpload(result: Result) {
    act(() => void result.current.startUpload(tiff()))
    await act(async () => uploads.at(-1)!.answer(422, { error: 'Bad file.' }))
  }

  // Starts the download of the first image. The returned function ends it.
  function startDownload(result: Result) {
    let end!: (result: 'failed') => void
    vi.mocked(saveImage).mockReturnValueOnce(new Promise((resolve) => (end = resolve)))
    act(() => void result.current.download(result.current.images[0]))
    return () => act(async () => end('failed'))
  }

  it('adds a failure for an upload that fails', async () => {
    const result = await start()

    await failUpload(result)

    expect(result.current.failures).toEqual([uploadFailure])
    expect(result.current.uploadMessage).toBe('Bad file.')
  })

  it('adds no failure for a refused file', async () => {
    const result = await start()
    const refused = [
      new File(['data'], 'photo.png'),
      new File([], 'a.tif'),
      new File([new Uint8Array(5_000_001)], 'a.tif'),
    ]
    for (const file of refused) {
      await act(async () => void (await result.current.startUpload(file)))
      expect(result.current.failures).toEqual([])
    }
    act(() => void result.current.startUpload(tiff('a.tif')))
    await act(async () => void (await result.current.startUpload(tiff('b.tif'))))

    expect(result.current.uploadMessage).toBe(waitText)
    expect(result.current.failures).toEqual([])
  })

  it('removes the failure of the upload when a new one starts', async () => {
    const result = await start()
    await failUpload(result)

    act(() => void result.current.startUpload(tiff('b.tif')))

    expect(result.current.failures).toEqual([])
  })

  it('keeps it when the new file is refused', async () => {
    const result = await start()
    await failUpload(result)

    await act(async () => void (await result.current.startUpload(new File([], 'b.tif'))))

    expect(result.current.failures).toEqual([uploadFailure])
  })

  it('adds a failure for a download, newest last, and removes it when that image is saved again', async () => {
    const result = await start()
    await failUpload(result)
    const end = startDownload(result)

    await end()
    expect(result.current.failures).toEqual([uploadFailure, downloadFailure])

    startDownload(result)
    expect(result.current.failures).toEqual([uploadFailure])
  })

  async function removeFirst(result: Result, answer = new Response(null, { status: 204 })) {
    vi.stubGlobal('confirm', () => true)
    fetchMock.mockResolvedValueOnce(answer)
    await act(async () => void (await result.current.remove(result.current.images[0])))
  }

  it('removes the failure of a deleted image', async () => {
    const result = await start()
    await failUpload(result)
    await startDownload(result)()

    await removeFirst(result)

    expect(result.current.failures).toEqual([uploadFailure])
  })

  it('adds none when the image is deleted during the save', async () => {
    const result = await start()
    const end = startDownload(result)
    await removeFirst(result)

    await end()

    expect(result.current.failures).toEqual([])
  })

  it('removes one that was added while the server deleted the image', async () => {
    const result = await start()
    const end = startDownload(result)
    let answer!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))
    vi.stubGlobal('confirm', () => true)
    let gone!: Promise<boolean>
    act(() => void (gone = result.current.remove(result.current.images[0])))
    await end()
    expect(result.current.failures).toEqual([downloadFailure])

    await act(async () => {
      answer(new Response(null, { status: 204 }))
      await gone
    })

    expect(result.current.failures).toEqual([])
  })

  it('adds a failure for a delete, and removes it when that image is deleted again', async () => {
    const result = await start()
    await failUpload(result)
    const deleteFailure = {
      kind: 'delete',
      id: '1',
      name: 'old.tif',
      text: 'old.tif could not be removed. Please try again.',
    }

    await removeFirst(result, json(500, { error: 'x' }))
    expect(result.current.failures).toEqual([uploadFailure, deleteFailure])

    // "Cancel" in the question changes nothing.
    vi.stubGlobal('confirm', () => false)
    await act(async () => void (await result.current.remove(result.current.images[0])))
    expect(result.current.failures).toEqual([uploadFailure, deleteFailure])

    let answer!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))
    vi.stubGlobal('confirm', () => true)
    let gone!: Promise<boolean>
    act(() => void (gone = result.current.remove(result.current.images[0])))
    expect(result.current.failures).toEqual([uploadFailure])

    await act(async () => {
      answer(new Response(null, { status: 204 }))
      await gone
    })
    expect(result.current.failures).toEqual([uploadFailure])
  })

  it('removes the failure of a delete when a second delete of the image works', async () => {
    const result = await start()
    const image = result.current.images[0]
    let answer!: (response: Response) => void
    fetchMock.mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))
    vi.stubGlobal('confirm', () => true)
    let gone!: Promise<boolean>
    act(() => void (gone = result.current.remove(image)))
    await removeFirst(result, json(500, { error: 'x' }))
    expect(result.current.failures).toHaveLength(1)

    await act(async () => {
      answer(new Response(null, { status: 204 }))
      await gone
    })

    expect(result.current.failures).toEqual([])
  })

  it('keeps the failures of an image that could not be deleted, also when another is deleted', async () => {
    const two = [record('1', 'old.tif'), record('2', 'two.tif')]
    fetchMock.mockImplementation(async (url) =>
      url === '/api/config' ? json(200, { max_file_bytes: 5_000_000 }) : json(200, two),
    )
    const result = await start()
    await startDownload(result)()
    await removeFirst(result, json(500, { error: 'x' }))
    const kinds = () => result.current.failures.map((failure) => `${failure.kind} ${failure.id}`)
    expect(kinds()).toEqual(['download 1', 'delete 1'])

    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }))
    await act(async () => void (await result.current.remove(result.current.images[1])))

    expect(result.current.images).toHaveLength(1)
    expect(kinds()).toEqual(['download 1', 'delete 1'])
  })

  it('keeps the failure of another image', async () => {
    const two = [record('1', 'old.tif'), record('2', 'two.tif')]
    fetchMock.mockImplementation(async (url) =>
      url === '/api/config' ? json(200, { max_file_bytes: 5_000_000 }) : json(200, two),
    )
    const result = await start()
    const second = {
      kind: 'download',
      id: '2',
      name: 'two.tif',
      text: 'two.tif could not be downloaded. Please try again.',
    }
    const failSecond = async () => {
      vi.mocked(saveImage).mockResolvedValueOnce('failed')
      await act(async () => void (await result.current.download(result.current.images[1])))
    }
    await startDownload(result)()
    await failSecond()
    expect(result.current.failures).toEqual([downloadFailure, second])

    act(() => result.current.dismissFailure(result.current.failures[0]))
    expect(result.current.failures).toEqual([second])

    await startDownload(result)()
    const end = startDownload(result) // saves the first image again
    expect(result.current.failures).toEqual([second])

    await end()
    await removeFirst(result)
    expect(result.current.failures).toEqual([second])
  })

  it('keeps the failure of a download when an upload starts', async () => {
    const result = await start()
    await startDownload(result)()

    act(() => void result.current.startUpload(tiff()))

    expect(result.current.failures).toEqual([downloadFailure])
  })

  it('dismisses one', async () => {
    const result = await start()
    await failUpload(result)
    await startDownload(result)()

    act(() => result.current.dismissFailure(result.current.failures[0]))

    expect(result.current.failures).toEqual([downloadFailure])
  })
})
