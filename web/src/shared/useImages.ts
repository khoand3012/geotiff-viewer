import { useEffect, useRef, useState } from 'react'
import { ApiError, deleteImage, getConfig, listImages, uploadImage, type ImageRecord } from './api.ts'
import { problemWith } from './uploadRules.ts'
import { useDownloads, type Downloads } from './useDownloads.ts'

const busy = 'Wait until the running upload is finished.'

const notSent =
  'The upload did not finish. Check that the server is running and try again. If the file has changed, choose it again.'

export interface Upload {
  file: File
  sent: number // the sent part of the file, from 0 to 1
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
}

// The list of images, the one upload and the downloads. It belongs to a page, so
// that they go on when the part that started them disappears.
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
  const { downloads, download, forget } = useDownloads()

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
      setUploadMessage(error instanceof ApiError && error.message ? error.message : notSent)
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
    download,
  }
}
