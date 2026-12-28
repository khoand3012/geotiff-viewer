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
    <div className="mt-3">
      {/* Without a value, the bar moves but shows no part. */}
      <progress
        className="block h-2 w-full accent-accent"
        aria-label="Upload progress"
        value={complete ? undefined : sent}
      />
      <p className="mt-1 mb-0 text-[0.875rem] text-muted tabular-nums">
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
    <form className="mt-6 mb-8" onSubmit={submit}>
      <div className="flex flex-wrap gap-3">
        <div
          className="relative flex min-w-0 flex-[1_1_18rem] items-center gap-4 rounded-xl border border-dashed
            border-line-strong bg-surface px-5 py-4 [transition:background-color_0.2s,border-color_0.2s]
            hover:not-has-[input:disabled]:border-accent hover:not-has-[input:disabled]:bg-raised
            has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2
            has-[input:focus-visible]:outline-accent"
        >
          <svg className="flex-none text-muted" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 16V4m-5 5 5-5 5 5M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" />
          </svg>
          <div className="min-w-0">
            <span className="block font-medium wrap-anywhere">
              {file ? `${file.name} (${fileSize(file.size)})` : 'Choose a file or drop it here'}
            </span>
            <label className="block text-[0.875rem] text-muted" htmlFor="file">
              GeoTIFF file (.tif or .tiff
              {maxFileBytes !== null && `, up to ${limitText(maxFileBytes)}`})
            </label>
          </div>
          {/* The invisible file input covers the box. So a click or a dropped file
              anywhere in the box works without extra code. */}
          <input
            ref={input}
            className="absolute inset-0 size-full cursor-pointer opacity-0 file:cursor-pointer
              disabled:cursor-default disabled:file:cursor-default"
            id="file"
            type="file"
            accept=".tif,.tiff"
            disabled={uploading}
            onChange={choose}
          />
        </div>
        <button
          className="inline-flex min-h-11 min-w-34 items-center justify-center gap-2 rounded-xl max-sm:flex-1
            enabled:border-transparent enabled:bg-accent enabled:font-semibold enabled:text-on-accent
            enabled:hover:bg-accent-hover"
          type="submit"
          disabled={!file || uploading}
        >
          {uploading && (
            <span
              className="size-4 animate-spin rounded-[50%] border-2 border-line-strong border-t-accent
                [animation-duration:0.8s] motion-reduce:[animation-duration:3s]"
              aria-hidden="true"
            />
          )}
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
