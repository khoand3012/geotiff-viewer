import { X } from 'lucide-react'
import IconButton from './IconButton.tsx'
import type { Failure } from './useImages.ts'

interface Props {
  failures: Failure[]
  onClose(failure: Failure): void
}

// The failures, over the page, at the bottom right. It moves nothing and does
// not take the focus. It stays above the credit of the basemap, and below
// the text for a dragged file and the tooltips.
export default function FailureNotice({ failures, onClose }: Props) {
  if (failures.length === 0) return null
  return (
    // Only the messages take the pointer: the page around them can still be used.
    // Reversed, with the newest first: a stack that is too high opens at the newest.
    <div className="pointer-events-none fixed inset-x-0 bottom-12 z-20 flex max-h-[50dvh] flex-col-reverse items-end gap-2 overflow-y-auto px-4">
      {failures.toReversed().map((failure) => (
        <div
          key={`${failure.kind} ${failure.id}`}
          className="pointer-events-auto flex max-w-lg items-start gap-2 rounded-lg border border-danger bg-surface py-1 pr-1 pl-3.5 shadow-lg"
        >
          <p className="message my-2 min-w-0 wrap-anywhere" role="alert">
            {failure.text}
          </p>
          <IconButton
            className="min-w-10 pointer-coarse:min-w-11"
            aria-label={`Close the message for ${failure.name}`}
            tooltip="Close"
            onClick={() => onClose(failure)}
          >
            <X size={16} />
          </IconButton>
        </div>
      ))}
    </div>
  )
}
