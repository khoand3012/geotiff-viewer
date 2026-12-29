import { useEffect, useRef, useState } from 'react'
import { ApiError, deleteImage, getConfig, listImages, uploadImage, type ImageRecord } from './api.ts'
import { downloadFailedText } from './imageText.ts'
import { problemWith } from './uploadRules.ts'
import { useDownloads, type Downloads } from './useDownloads.ts'

const busy = 'Wait until the running upload is finished.'

const notSent =
  'The upload did not finish. Check that the server is running and try again. If the file has changed, choose it again.'

export interface Upload {
  file: File
  sent: number // the sent part of the file, from 0 to 1
}

// A failed upload or download that the user has not seen.
export interface Failure {
  kind: 'upload' | 'download'
  id: string // of the image; empty for an upload
  name: string // of the file
  text: string // the whole message, with the name
}

export interface Images {
  images: ImageRecord[] // newest first
  loaded: boolean
  loadFailed: boolean
  maxFileBytes: number | null // null while the limit is not known
  upload: Upload | null // null when none runs
  uploadMessage: string | null
  // Checks and sends. null: refused or failed, and uploadMessage says why.
  startUpload(file: File): Promise<ImageRecord | null>
  setUploadMessage(message: string | null): void
  removeFailed: boolean
  remove(image: ImageRecord): Promise<boolean> // asks first; true when it is gone
  downloads: Downloads['downloads']
  download: Downloads['download']
  failures: Failure[] // not seen yet, newest last
  dismissFailure(failure: Failure): void
  dismissFailures(kind?: Failure['kind']): void // without a kind: all
}

// The list of images, the one upload, the downloads and their failures. It
// belongs to a page, so that they go on when the part that started them
// disappears.
export function useImages(): Images {
  const [images, setImages] = useState<ImageRecord[]>([])
  const [loaded, setLoaded] = useState(false)
  const [loadFailed, setLoadFailed] = useState(false)
  const [maxFileBytes, setMaxFileBytes] = useState<number | null>(null)
  const [upload, setUpload] = useState<Upload | null>(null)
  const [uploadMessage, setUploadMessage] = useState<string | null>(null)
  const [removeFailed, setRemoveFailed] = useState(false)
  // Two calls can come before React renders again. The state is then old.
  const uploading = useRef(false)
  const [failures, setFailures] = useState<Failure[]>([])
  const { downloads, download, forget } = useDownloads(({ id, original_name: name }) =>
    addFailure({ kind: 'download', id, name, text: downloadFailedText(name) }),
  )

  // The same list when nothing is removed: an effect that removes failures would
  // else run for ever.
  function removeFailures(gone: (failure: Failure) => boolean) {
    setFailures((current) => (current.some(gone) ? current.filter((f) => !gone(f)) : current))
  }

  // At most one for each kind and image.
  function addFailure(failure: Failure) {
    setFailures((current) => [
      ...current.filter((f) => f.kind !== failure.kind || f.id !== failure.id),
      failure,
    ])
  }

  function dismissFailure({ kind, id }: Failure) {
    removeFailures((f) => f.kind === kind && f.id === id)
  }

  function dismissFailures(kind?: Failure['kind']) {
    removeFailures((f) => !kind || f.kind === kind)
  }

  useEffect(() => {
    listImages().then(
      (list) => {
        // An upload can finish before the list arrives. Keep its image first.
        setImages((added) => [...added.filter((a) => !list.some((i) => i.id === a.id)), ...list])
        setLoaded(true)
      },
      () => setLoadFailed(true),
    )
  }, [])

  // The largest file that the server accepts. Without an answer, no limit is
  // shown, and the server still refuses a larger file.
  useEffect(() => {
    const controller = new AbortController()
    getConfig(controller.signal).then(
      (config) => {
        if (config.max_file_bytes > 0) setMaxFileBytes(config.max_file_bytes)
      },
      () => {},
    )
    return () => controller.abort()
  }, [])

  async function startUpload(file: File): Promise<ImageRecord | null> {
    if (uploading.current) {
      setUploadMessage(busy)
      return null
    }
    const problem = problemWith(file, maxFileBytes)
    setUploadMessage(problem)
    if (problem) return null

    dismissFailures('upload')
    uploading.current = true
    setUpload({ file, sent: 0 })
    try {
      const image = await uploadImage(file, (sent) => setUpload({ file, sent }))
      // The list can arrive during the upload and already have the image.
      setImages((current) => [image, ...current.filter((i) => i.id !== image.id)])
      // No longer true. Another message stays.
      setUploadMessage((message) => (message === busy ? null : message))
      return image
    } catch (error) {
      const message = error instanceof ApiError && error.message ? error.message : notSent
      setUploadMessage(message)
      const text = `${file.name} could not be uploaded. ${message}`
      addFailure({ kind: 'upload', id: '', name: file.name, text })
      return null
    } finally {
      uploading.current = false
      setUpload(null)
    }
  }

  async function remove({ id }: ImageRecord): Promise<boolean> {
    if (!window.confirm('Remove this image from the list? The file stays on the server.')) return false
    setRemoveFailed(false)
    try {
      await deleteImage(id)
    } catch (error) {
      // 404 means that the image is already hidden.
      if (!(error instanceof ApiError && error.status === 404)) {
        setRemoveFailed(true)
        return false
      }
    }
    setImages((current) => current.filter((i) => i.id !== id))
    forget(id)
    // Also one that was added while the server deleted the image.
    removeFailures((f) => f.kind === 'download' && f.id === id)
    return true
  }

  return {
    images,
    loaded,
    loadFailed,
    maxFileBytes,
    upload,
    uploadMessage,
    startUpload,
    setUploadMessage,
    removeFailed,
    remove,
    downloads,
    // Not async: nothing may be awaited before the "Save as" window.
    download(image) {
      removeFailures((f) => f.kind === 'download' && f.id === image.id)
      return download(image)
    },
    failures,
    dismissFailure,
    dismissFailures,
  }
}
