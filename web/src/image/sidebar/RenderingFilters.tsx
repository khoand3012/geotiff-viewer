import { filterOf, type Filter, type Rendering } from './rendering.ts'

const CHANNELS = ['feFuncR', 'feFuncG', 'feFuncB'] as const // not A: the alpha stays

// The SVG filters that the layers and the legend name in their CSS.
export default function RenderingFilters({ renderings }: { renderings: Rendering[] }) {
  // One for each id.
  const filters = new Map<string, Filter>()
  for (const rendering of renderings) {
    const filter = filterOf(rendering)
    if (filter) filters.set(filter.id, filter)
  }
  return (
    // No size, but not "display: none": some browsers then ignore the filters.
    <svg aria-hidden="true" width="0" height="0" className="absolute">
      {[...filters.values()].map(({ id, slope, intercept, exponent, matrix }) => (
        // Without sRGB, the browser calculates with other values.
        <filter key={id} id={id} colorInterpolationFilters="sRGB">
          <feComponentTransfer>
            {CHANNELS.map((Channel) => (
              <Channel key={Channel} type="linear" slope={slope} intercept={intercept} />
            ))}
          </feComponentTransfer>
          <feComponentTransfer>
            {CHANNELS.map((Channel) => (
              <Channel key={Channel} type="gamma" exponent={exponent} />
            ))}
          </feComponentTransfer>
          <feColorMatrix type="matrix" values={matrix.join(' ')} />
        </filter>
      ))}
    </svg>
  )
}
