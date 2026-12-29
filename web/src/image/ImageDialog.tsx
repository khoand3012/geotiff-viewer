import { useEffect, useRef } from 'react'
import type { ImageRecord } from '../shared/api.ts'
import type { Images } from '../shared/useImages.ts'
import ImageView from './ImageView.tsx'

interface Props {
  image: ImageRecord
  images: Images // of the list page
  onClose: () => void
}

// The viewer over the whole list page. The browser's own dialog closes with
// Escape, keeps the focus inside, and gives it back to the clicked image.
export default function ImageDialog({ image, images, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const scrolled = useRef(0) // of the page below, before the viewer opened

  // No clean-up: it would send a late "close" event in StrictMode, which
  // closes the dialog that has just opened.
  useEffect(() => {
    if (dialog.current!.open) return
    scrolled.current = window.scrollY
    dialog.current!.showModal()
  }, [])

  // While the viewer is open, the page is wider and its content can move.
  function close() {
    if (window.scrollY !== scrolled.current) window.scrollTo(0, scrolled.current)
    onClose()
  }

  return (
    <dialog
      ref={dialog}
      // The whole screen: styles.css takes the scroll bar of the page away while
      // a dialog is open. The keyframes of `appear` are in styles.css.
      className="m-0 h-dvh max-h-none w-full max-w-none overflow-hidden border-0 bg-surface p-0 text-inherit
        motion-safe:open:[animation:appear_0.2s_ease-out]"
      aria-label={image.original_name}
      onClose={close}
    >
      <ImageView image={image} images={images}>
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
