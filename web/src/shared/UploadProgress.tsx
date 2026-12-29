import { fileSize } from './uploadRules.ts'

export default function UploadProgress({ sent, size }: { sent: number; size: number }) {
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
