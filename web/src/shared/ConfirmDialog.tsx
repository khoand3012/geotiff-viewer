import { useEffect, useId, useRef } from 'react'

interface ConfirmProps {
  question: string
  action: string // the text of the button that says yes
  onConfirm(): void
  onCancel(): void // also for Escape
}

// A question in a small window over the viewer. It is open as long as it is in
// the page.
export default function ConfirmDialog({ question, action, onConfirm, onCancel }: ConfirmProps) {
  const dialog = useRef<HTMLDialogElement>(null)
  const cancel = useRef<HTMLButtonElement>(null)
  const confirmed = useRef(false)
  const id = useId()

  // No clean-up, as in ImageDialog.tsx. The focus is on "Cancel", so that Enter
  // drops nothing by mistake.
  useEffect(() => {
    if (!dialog.current!.open) dialog.current!.showModal()
    cancel.current!.focus()
  }, [])

  // Escape is taken here, so that the browser closes nothing itself. It groups
  // the windows that were opened without a click or a typed character, and would
  // close the viewer with this one. The focus can be on the body, after a click
  // on the dark area.
  useEffect(() => {
    const escape = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      event.preventDefault()
      dialog.current!.close()
    }
    document.addEventListener('keydown', escape)
    return () => document.removeEventListener('keydown', escape)
  }, [])

  return (
    <dialog
      ref={dialog}
      className="m-auto w-[min(24rem,calc(100vw-2rem))] rounded-xl border border-line-strong bg-surface p-4 text-inherit backdrop:bg-[rgb(0_0_0/50%)]"
      aria-labelledby={id}
      // Always closed before the answer: only then does the browser give the
      // focus back. React would pass both events on to the viewer's dialog.
      onClose={(event) => {
        event.stopPropagation()
        if (confirmed.current) onConfirm()
        else onCancel()
      }}
      onCancel={(event) => {
        event.stopPropagation()
        event.preventDefault()
        dialog.current!.close()
      }}
    >
      <p id={id} className="m-0">
        {question}
      </p>
      <div className="mt-4 flex justify-end gap-2">
        <button ref={cancel} type="button" onClick={() => dialog.current!.close()}>
          Cancel
        </button>
        <button
          type="button"
          onClick={() => {
            confirmed.current = true
            dialog.current!.close()
          }}
        >
          {action}
        </button>
      </div>
    </dialog>
  )
}
