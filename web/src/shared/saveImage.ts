import type { ImageRecord } from './api.ts'

// The used part of the "Save as" window. TypeScript does not know it. Only
// Chrome and Edge have it, on this computer or over HTTPS.
interface SaveHandle {
  createWritable(): Promise<WritableStream<Uint8Array>>
  getFile(): Promise<{ size: number }>
  remove?(): Promise<void>
}

type SaveWindow = Window & {
  showSaveFilePicker?: (options: { suggestedName: string }) => Promise<SaveHandle>
}

// Saves the original file. "started": the browser downloads it on its own.
export async function saveImage(image: ImageRecord): Promise<'saved' | 'started' | 'cancelled' | 'failed'> {
  const url = `/api/images/${encodeURIComponent(image.id)}/file`
  const page: SaveWindow = window
  if (!page.showSaveFilePicker) {
    const link = document.createElement('a')
    link.href = url
    link.download = image.original_name
    document.body.append(link)
    link.click()
    link.remove()
    return 'started'
  }

  // The browser empties an existing file when the user confirms the window, so
  // nothing after that can keep the old content. So first check that the file
  // can be had.
  if (!(await available(url))) return 'failed'

  // The browser opens the window only for some seconds after a click. Later, it
  // refuses with an error that is not an AbortError.
  let handle: SaveHandle
  try {
    handle = await page.showSaveFilePicker({ suggestedName: image.original_name })
  } catch (error) {
    return (error as Error).name === 'AbortError' ? 'cancelled' : 'failed'
  }

  // After a failure, the writable is aborted, so that no part of the file stays.
  let writable: WritableStream<Uint8Array> | undefined
  try {
    writable = await handle.createWritable()
    const response = await fetch(url)
    if (!response.ok || !response.body) throw new Error('No file')
    await response.body.pipeTo(writable) // closes it, or aborts it on an error
    return 'saved'
  } catch {
    await writable?.abort().catch(() => {})
    await removeIfEmpty(handle)
    return 'failed'
  }
}

// Shorter than the time in which the browser still opens the window.
const checkLimit = 4000

// The limit is only for this request, not for the download.
async function available(url: string): Promise<boolean> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), checkLimit)
  try {
    return (await fetch(url, { method: 'HEAD', signal: controller.signal })).ok
  } catch {
    return false
  } finally {
    clearTimeout(timer)
  }
}

// After a failed save, an empty file is left over: a new one, or one that the
// browser has emptied. A file with content is never removed.
async function removeIfEmpty(handle: SaveHandle) {
  try {
    if ((await handle.getFile()).size === 0) await handle.remove?.()
  } catch {
    // The file stays. The result already says that the save failed.
  }
}
