import { roundedLimit } from './display.ts'
import type { Layer } from './layers.ts'
import { gradient } from './ramps.ts'
import { filterStyle } from './rendering.ts'

function Swatch({ color, filter }: { color: string; filter?: string }) {
  return (
    // The filter is on the inner element: it must not change the border.
    <span aria-hidden="true" className="size-3 flex-none rounded-sm border border-line">
      <span className="block size-full rounded-[3px]" style={{ backgroundColor: color, filter }} />
    </span>
  )
}

// Which colour a value of a layer has on the map, below its row.
export default function Legend({ layer }: { layer: Layer }) {
  const { settings, display, image } = layer
  // As on the map, for the colours only. Not the opacity.
  const filter = filterStyle(layer.rendering)
  const legend = display?.legend
  // A hillshade has no colour for each value.
  if (!legend || settings.type === 'automatic' || settings.type === 'rgb') return null
  if (settings.type === 'hillshade') return null
  const name = image.band_names[settings.band - 1]
  const { entries } = legend
  // Only classes have limits.
  const limit = (i: number) =>
    settings.type === 'codes'
      ? entries[i].value!
      : roundedLimit(entries[i].value!, settings.ranges[0])

  return (
    <div
      role="group"
      aria-label={`Legend of ${image.original_name}`}
      className="relative basis-full pl-10 text-[0.75rem] tabular-nums wrap-anywhere"
    >
      {name && <span className="block text-muted">{name}</span>}
      {legend.kind === 'codes' ? (
        <ul className="relative m-0 max-h-48 list-none overflow-y-auto p-0">
          {entries.map(({ value, color }, i) => (
            <li key={i} className="flex items-center gap-2">
              <Swatch color={color} filter={filter} />
              {value ?? 'Other'}
            </li>
          ))}
        </ul>
      ) : legend.kind === 'classes' ? (
        <ul className="m-0 list-none p-0">
          {entries.map(({ value, color }, i) => (
            <li key={i} className="flex items-center gap-2">
              <Swatch color={color} filter={filter} />
              {i === 0
                ? `≤ ${limit(i)}`
                : value === null
                  ? `> ${limit(i - 1)}`
                  : `${limit(i - 1)} – ${limit(i)}`}
            </li>
          ))}
        </ul>
      ) : entries.length === 1 ? (
        <span className="flex items-center gap-2">
          <Swatch color={entries[0].color} filter={filter} />
          {entries[0].value}
        </span>
      ) : (
        <>
          <span
            aria-hidden="true"
            data-testid="strip"
            className="block h-3 rounded-sm"
            style={{ backgroundImage: gradient(entries.map((entry) => entry.color)), filter }}
          />
          <span className="flex justify-between gap-2">
            <span>
              <span className="sr-only">Lowest value: </span>
              {entries[0].value}
            </span>
            <span>
              <span className="sr-only">Highest value: </span>
              {entries.at(-1)!.value}
            </span>
          </span>
        </>
      )}
    </div>
  )
}
