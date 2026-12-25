import { useRef, useState, type ChangeEvent, type SubmitEvent } from 'react'
import { ApiError, MAX_FILE_BYTES, uploadImage, type ImageRecord } from './api.ts'

const notSent = 'The upload did not finish. Check that the server is running and try again.'

// These checks save the user a long upload. The server's own checks protect
// the app. The size check matters most: the server closes the connection for a
// file that is too large, and the browser may then show only a network error.
function problemWith(file: File): string | null {
  if (!/\.tiff?$/i.test(file.name)) return 'Choose a .tif or .tiff file.'
  if (file.size === 0) return 'This file is empty.'
  if (file.size > MAX_FILE_BYTES) return 'The file is too large. The limit is 500 MB.'
  return null
}

export default function UploadForm({ onUploaded }: { onUploaded: (image: ImageRecord) => void }) {
  const [file, setFile] = useState<File | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [uploading, setUploading] = useState(false)
  const input = useRef<HTMLInputElement>(null)

  function choose(event: ChangeEvent<HTMLInputElement>) {
    setFile(event.target.files?.[0] ?? null)
    setMessage(null)
  }

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!file || uploading) return
    const problem = problemWith(file)
    setMessage(problem)
    if (problem) return

    setUploading(true)
    try {
      onUploaded(await uploadImage(file))
      if (input.current) input.current.value = '' // empties the file input
      setFile(null)
    } catch (error) {
      setMessage(error instanceof ApiError && error.message ? error.message : notSent)
    } finally {
      setUploading(false)
    }
  }

  return (
    <form className="upload" onSubmit={submit}>
      <label htmlFor="file">GeoTIFF file (.tif or .tiff, up to 500 MB)</label>
      <div className="upload-row">
        <input ref={input} id="file" type="file" accept=".tif,.tiff" disabled={uploading} onChange={choose} />
        <button type="submit" disabled={!file || uploading}>
          {uploading ? 'Uploading…' : 'Upload'}
        </button>
      </div>
      {message && (
        <p className="message" role="alert">
          {message}
        </p>
      )}
    </form>
  )
}
