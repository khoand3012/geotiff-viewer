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
      className="image-dialog"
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
        <button type="button" className="close" aria-label="Close" onClick={() => dialog.current!.close()}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6 6 18" />
          </svg>
        </button>
      </ImageView>
    </dialog>
  )
}
