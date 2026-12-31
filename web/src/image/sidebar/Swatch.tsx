// A small square in one colour, for the lists that say what a colour means.
export default function Swatch({ color, filter }: { color: string; filter?: string }) {
  return (
    // The filter is on the inner element: it must not change the border.
    <span aria-hidden="true" className="size-3 flex-none rounded-sm border border-line">
      <span className="block size-full rounded-[3px]" style={{ backgroundColor: color, filter }} />
    </span>
  )
}
