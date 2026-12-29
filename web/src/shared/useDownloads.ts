import { useRef, useState } from 'react'
import type { ImageRecord } from './api.ts'
import { saveImage } from './saveImage.ts'

type State = 'saving' | 'failed'

export interface Downloads {
  downloads: ReadonlyMap<string, State> // by image id; no entry: nothing to show
  download(image: ImageRecord): Promise<void>
  forget(id: string): void // of a deleted image; a save that is still running then says nothing
}

// The downloads. They belong to a page, so that their state stays when the row
// that started one disappears. Several can run at the same time.
export function useDownloads(onFailed?: (image: ImageRecord) => void): Downloads {
  const [downloads, setDownloads] = useState<ReadonlyMap<string, State>>(new Map())
  // Two calls can come before React renders again. The state is then old.
  const saving = useRef(new Set<string>())

  function setState(id: string, state: State | null) {
    setDownloads((current) => {
      const next = new Map(current)
      if (state) next.set(id, state)
      else next.delete(id)
      return next
    })
  }

  async function download(image: ImageRecord) {
    const { id } = image
    if (saving.current.has(id)) return
    saving.current.add(id)
    setState(id, 'saving')
    // Nothing is awaited before this: the browser allows the "Save as" window
    // only for some seconds after the click.
    // An error counts as a failure: else "saving" would stay until a reload.
    const result = await saveImage(image).catch(() => 'failed' as const)
    // Not there any more: the image was forgotten during the save.
    if (!saving.current.delete(id)) return
    setState(id, result === 'failed' ? 'failed' : null)
    if (result === 'failed') onFailed?.(image)
  }

  function forget(id: string) {
    saving.current.delete(id)
    setState(id, null)
  }

  return { downloads, download, forget }
}
