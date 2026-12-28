import { useRef, useState, type ChangeEvent, type SubmitEvent } from 'react'
import { ApiError, uploadImage, type ImageRecord } from '../shared/api.ts'

const notSent =
  'The upload did not finish. Check that the server is running and try again. If the file has changed, choose it again.'

// The server's limit is a whole number of MB.
const limitText = (bytes: number) => `${bytes / 1_000_000} MB`

// These checks save the user a long upload. The server's own checks protect
// the app. The size check matters most: the server closes the connection for a
// file that is too large, and the browser may then show only a network error.
// Without a known limit (null), only the server checks the size.
function problemWith(file: File, maxBytes: number | null): string | null {
  if (!/\.tiff?$/i.test(file.name)) return 'Choose a .tif or .tiff file.'
  if (file.size === 0) return 'This file is empty.'
  if (maxBytes !== null && file.size > maxBytes) {
    return `The file is too large. The limit is ${limitText(maxBytes)}.`
  }
  return null
}

// Decimal units, like the limit.
function fileSize(bytes: number): string {
  if (bytes < 1000) return `${bytes} B`
  if (bytes < 1_000_000) return `${(bytes / 1000).toFixed(1)} kB`
  return `${(bytes / 1_000_000).toFixed(1)} MB`
}

function Progress({ sent, size }: { sent: number; size: number }) {
  const complete = sent >= 1
  return (
    <div className="upload-progress">
      {/* Without a value, the bar moves but shows no part. */}
      <progress aria-label="Upload progress" value={complete ? undefined : sent} />
      <p>
        {complete
          ? 'Upload complete. The server is making the pictures…'
          : `${Math.floor(sent * 100)}% (${fileSize(Math.round(sent * size))} of ${fileSize(size)})`}
      </p>
    </div>
  )
}

interface Props {
  maxFileBytes: number | null // null while the limit is not known
  onUploaded: (image: ImageRecord) => void
}

export default function UploadForm({ maxFileBytes, onUploaded }: Props) {
  const [file, setFile] = useState<File | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [uploading, setUploading] = useState(false)
  const [sent, setSent] = useState(0) // the sent part of the file, from 0 to 1
  const input = useRef<HTMLInputElement>(null)

  function choose(event: ChangeEvent<HTMLInputElement>) {
    setFile(event.target.files?.[0] ?? null)
    setMessage(null)
  }

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!file || uploading) return
    const problem = problemWith(file, maxFileBytes)
    setMessage(problem)
    if (problem) return

    setSent(0)
    setUploading(true)
    try {
      onUploaded(await uploadImage(file, setSent))
      if (input.current) input.current.value = '' // empties the file input
      setFile(null)
    } catch (error) {
      setMessage(error instanceof ApiError && error.message ? error.message : notSent)
      // The browser cannot send a file that has changed since it was chosen. It
      // reports the same path as a new choice only when the input is empty.
      if (input.current) input.current.value = ''
    } finally {
      setUploading(false)
    }
  }

  return (
    <form className="upload" onSubmit={submit}>
      <div className="upload-row">
        <div className="file-box">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 16V4m-5 5 5-5 5 5M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" />
          </svg>
          <div className="file-text">
            <span className="file-name">
              {file ? `${file.name} (${fileSize(file.size)})` : 'Choose a file or drop it here'}
            </span>
            <label htmlFor="file">
              GeoTIFF file (.tif or .tiff
              {maxFileBytes !== null && `, up to ${limitText(maxFileBytes)}`})
            </label>
          </div>
          <input ref={input} id="file" type="file" accept=".tif,.tiff" disabled={uploading} onChange={choose} />
        </div>
        <button type="submit" disabled={!file || uploading}>
          {uploading && <span className="spinner" aria-hidden="true" />}
          {uploading ? 'Uploading…' : 'Upload'}
        </button>
      </div>
      {message && (
        <p className="message" role="alert">
          {message}
        </p>
      )}
      {uploading && file && <Progress sent={sent} size={file.size} />}
    </form>
  )
}
