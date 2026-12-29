import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ImageRecord } from './api.ts'
import { saveImage } from './saveImage.ts'
import { useDownloads } from './useDownloads.ts'

vi.mock('./saveImage.ts', () => ({ saveImage: vi.fn() }))

beforeEach(() => vi.mocked(saveImage).mockReset())
afterEach(cleanup)

const image = (id: string) => ({ id, original_name: `${id}.tif` }) as ImageRecord

type Result = Awaited<ReturnType<typeof saveImage>>

// A download that ends when the test says so.
function slowSave() {
  let end!: (result: Result) => void
  vi.mocked(saveImage).mockReturnValueOnce(new Promise((resolve) => (end = resolve)))
  return (result: Result) => act(async () => end(result))
}

function show() {
  const onFailed = vi.fn()
  const { result } = renderHook(() => useDownloads(onFailed))
  const download = (id: string) => act(() => void result.current.download(image(id)))
  return { result, onFailed, download }
}

describe('useDownloads', () => {
  it('says "saving" until the end, then nothing after "saved", "started" and "cancelled"', async () => {
    const { result, onFailed, download } = show()
    for (const answer of ['saved', 'started', 'cancelled'] as const) {
      const end = slowSave()
      download('a')
      expect(result.current.downloads.get('a')).toBe('saving')

      await end(answer)
      expect(result.current.downloads.get('a')).toBeUndefined()
    }
    expect(onFailed).not.toHaveBeenCalled()
  })

  it('says "failed" and tells it once', async () => {
    const { result, onFailed, download } = show()
    const end = slowSave()
    download('a')

    await end('failed')

    expect(result.current.downloads.get('a')).toBe('failed')
    expect(onFailed).toHaveBeenCalledExactlyOnceWith(image('a'))
  })

  it('says "failed" when the save throws an error', async () => {
    const { result, onFailed, download } = show()
    vi.mocked(saveImage).mockRejectedValueOnce(new Error('broken'))

    await act(async () => void download('a'))

    expect(result.current.downloads.get('a')).toBe('failed')
    expect(onFailed).toHaveBeenCalledExactlyOnceWith(image('a'))
  })

  it('starts one download for two calls in the same moment', () => {
    const { result } = show()
    slowSave()

    act(() => {
      void result.current.download(image('a'))
      void result.current.download(image('a'))
    })

    expect(saveImage).toHaveBeenCalledTimes(1)
  })

  it('keeps two images apart', async () => {
    const { result, download } = show()
    const endA = slowSave()
    slowSave()
    download('a')
    download('b')

    await endA('failed')

    expect(result.current.downloads.get('a')).toBe('failed')
    expect(result.current.downloads.get('b')).toBe('saving')
  })

  it('removes "failed" at the next try', async () => {
    const { result, download } = show()
    const end = slowSave()
    download('a')
    await end('failed')

    slowSave()
    download('a')

    expect(result.current.downloads.get('a')).toBe('saving')
  })

  it('says nothing about an image that was forgotten during the save', async () => {
    const { result, onFailed, download } = show()
    const end = slowSave()
    download('a')

    act(() => result.current.forget('a'))
    await end('failed')

    expect(result.current.downloads.has('a')).toBe(false)
    expect(onFailed).not.toHaveBeenCalled()
  })
})
