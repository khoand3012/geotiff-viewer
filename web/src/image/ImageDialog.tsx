import { useEffect, useRef } from 'react'
import type { ImageRecord } from '../shared/api.ts'
import ImageView from './ImageView.tsx'

// The whole image over the list. The browser's own dialog closes with Escape,
// keeps the focus inside, and gives it back to the clicked image.
export default function ImageDialog({ image, onClose }: { image: ImageRecord; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const pressedOutside = useRef(false)

  // No clean-up: it would send a late "close" event in StrictMode, which
  // closes the dialog that has just opened.
  useEffect(() => {
    if (!dialog.current!.open) dialog.current!.showModal()
  }, [])

  return (
    <dialog
      ref={dialog}
      // The reset removes the margin that keeps a dialog in the middle. The
      // keyframes of `appear` are in styles.css.
      className="m-auto h-[calc(100dvh-4rem)] max-h-none w-[calc(100vw-4rem)] max-w-none overflow-hidden
        rounded-xl border border-line-strong bg-surface p-0 text-inherit backdrop:bg-[rgb(0_0_0/70%)]
        motion-safe:open:[animation:appear_0.2s_ease-out] max-sm:h-dvh max-sm:w-screen max-sm:rounded-none
        max-sm:border-0"
      aria-label={image.original_name}
      onClose={onClose}
      // The content fills the dialog, so the dialog itself is only hit by a
      // press next to it. A drag that starts on the picture must not close it.
      onPointerDown={(event) => {
        pressedOutside.current = event.target === event.currentTarget
      }}
      onClick={(event) => {
        if (pressedOutside.current && event.target === event.currentTarget) event.currentTarget.close()
      }}
    >
      <ImageView image={image}>
        <button
          type="button"
          className="inline-flex min-w-10 flex-none items-center justify-center p-0 pointer-coarse:min-w-11"
          aria-label="Close"
          onClick={() => dialog.current!.close()}
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6 6 18" />
          </svg>
        </button>
      </ImageView>
    </dialog>
  )
}
