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

  // Nothing may be awaited before this line: the browser opens the window only
  // directly after a click.
  let handle: SaveHandle
  try {
    handle = await page.showSaveFilePicker({ suggestedName: image.original_name })
  } catch (error) {
    return (error as Error).name === 'AbortError' ? 'cancelled' : 'failed'
  }

  // The writable keeps the old file until it is closed, so it must be aborted
  // after a failure.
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

// The window makes a new file at once. An empty one is left over from this try.
// A file with content was there before, and stays.
async function removeIfEmpty(handle: SaveHandle) {
  try {
    if ((await handle.getFile()).size === 0) await handle.remove?.()
  } catch {
    // The file stays. The result already says that the save failed.
  }
}
