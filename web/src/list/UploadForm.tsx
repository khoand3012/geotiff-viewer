import { useRef, useState, type ChangeEvent, type SubmitEvent } from 'react'
import UploadProgress from '../shared/UploadProgress.tsx'
import { fileSize, limitText, problemWith } from '../shared/uploadRules.ts'
import type { Images } from '../shared/useImages.ts'

type Props = Pick<
  Images,
  'maxFileBytes' | 'upload' | 'uploadMessage' | 'startUpload' | 'setUploadMessage'
>

export default function UploadForm({
  maxFileBytes,
  upload,
  uploadMessage,
  startUpload,
  setUploadMessage,
}: Props) {
  const [file, setFile] = useState<File | null>(null)
  const uploading = upload !== null
  const input = useRef<HTMLInputElement>(null)

  function choose(event: ChangeEvent<HTMLInputElement>) {
    setFile(event.target.files?.[0] ?? null)
    setUploadMessage(null)
  }

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!file || uploading) return
    if (await startUpload(file)) setFile(null)
    else if (problemWith(file, maxFileBytes)) return // refused: nothing was sent
    // Empties the file input. After a failure too: the browser cannot send a
    // file that has changed since it was chosen. It reports the same path as a
    // new choice only when the input is empty.
    if (input.current) input.current.value = ''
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
      {uploadMessage && (
        <p className="message" role="alert">
          {uploadMessage}
        </p>
      )}
      {upload && <UploadProgress sent={upload.sent} size={upload.file.size} />}
    </form>
  )
}
