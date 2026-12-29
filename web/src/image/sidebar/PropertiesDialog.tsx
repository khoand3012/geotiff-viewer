import { useEffect, useRef } from 'react'
import { bandText, crsText, pixelSizeText, positionNotes } from '../../shared/imageText.ts'
import { fileSize } from '../../shared/uploadRules.ts'
import { placedOf, statusText, type Layer } from './layers.ts'

// All that applies to the position of a layer.
function positionLines(layer: Layer): string[] {
  const placed = placedOf(layer)
  if (!placed) return [statusText(layer)!]
  const { badge, notes } = positionNotes(placed)
  const lines = badge ? [badge, ...notes] : notes
  return lines.length > 0 ? lines : ['From the file']
}

// The data of one layer, in a small window over the viewer.
export default function PropertiesDialog({ layer, onClose }: { layer: Layer; onClose(): void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const { image } = layer

  // No clean-up, as in ImageDialog.tsx.
  useEffect(() => {
    if (!dialog.current!.open) dialog.current!.showModal()
  }, [])

  const terms = [
    ['Name', image.original_name],
    ['Uploaded', new Date(image.uploaded_at).toLocaleString()],
    ['File size', fileSize(image.file_size)],
    ['Size', `${image.width} × ${image.height} pixels`],
    ['Bands', bandText(image)],
    ['Data type', image.data_type],
    ['NoData', image.nodata ?? 'Not declared'],
    ['CRS', crsText(image, placedOf(layer))],
    ['Pixel size', pixelSizeText(image)],
  ]

  return (
    <dialog
      ref={dialog}
      className="m-auto w-[min(24rem,calc(100vw-2rem))] rounded-xl border border-line-strong bg-surface p-4 text-inherit backdrop:bg-[rgb(0_0_0/50%)]"
      aria-label={image.original_name}
      // Escape and the button close only this window. React would pass both
      // events on to the viewer's dialog.
      onClose={(event) => {
        event.stopPropagation()
        onClose()
      }}
      onCancel={(event) => event.stopPropagation()}
    >
      <dl className="m-0 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-[0.875rem]">
        {terms.map(([term, text]) => (
          <div key={term} className="contents">
            <dt className="text-muted">{term}</dt>
            <dd className="m-0 wrap-anywhere tabular-nums">{text}</dd>
          </div>
        ))}
        <div className="contents">
          <dt className="text-muted">Position</dt>
          <dd className="m-0">
            {positionLines(layer).map((note) => (
              <span key={note} className="block">
                {note}
              </span>
            ))}
          </dd>
        </div>
      </dl>
      <div className="mt-4 text-right">
        <button type="button" onClick={() => dialog.current!.close()}>
          Close
        </button>
      </div>
    </dialog>
  )
}
