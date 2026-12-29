import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef, useState, type ComponentProps } from 'react'
import {
  ApiError,
  getBand,
  getDisplay,
  type BandNumbers,
  type DisplayAnswer,
} from '../../shared/api.ts'
import IconButton from '../../shared/IconButton.tsx'
import { queryOf, rangeOf, startBands, type RangeMode, type Settings } from './display.ts'
import type { Layer } from './layers.ts'

interface Props {
  layer: Layer
  hidden: boolean // its tab is not shown
  onChange(settings: Settings, display: DisplayAnswer | null): void // the map shows it
  onClose(): void
}

// What the controls show. It can differ from what is on the map.
interface Draft {
  type: Settings['type']
  bands: number[] // red, green and blue, or the one band
  range: RangeMode
  ranges: ([number, number] | null)[] // for each band; null: not known yet
}

const automatic: Draft = { type: 'automatic', bands: [], range: 'percent', ranges: [] }

function draftOf(settings: Settings): Draft {
  if (settings.type === 'automatic') return automatic
  const bands = settings.type === 'rgb' ? settings.bands : [settings.band]
  return { type: settings.type, bands, range: settings.range, ranges: settings.ranges }
}

const CHANNELS = ['Red', 'Green', 'Blue']
const ENDS = [
  ['Min', 'minimum'],
  ['Max', 'maximum'],
] as const

const WRONG_ORDER = 'The minimum must be lower than the maximum.'

const control =
  'min-h-10 w-full min-w-0 rounded-lg border border-line bg-raised px-2 text-ink pointer-coarse:min-h-11'
const row = 'flex items-center gap-2'
const caption = 'w-12 flex-none text-muted'

interface ChoiceProps extends ComponentProps<'select'> {
  label: string
  onValue(value: string): void
}

// A list with its name before it.
function Choice({ label, onValue, ...select }: ChoiceProps) {
  return (
    <label className={row}>
      <span className={caption}>{label}</span>
      <select className={control} onChange={(event) => onValue(event.target.value)} {...select} />
    </label>
  )
}

// The settings of the display of one layer, in place of the list of layers.
export default function DisplayPanel({ layer, hidden, onChange, onClose }: Props) {
  const { id, original_name: name, band_count, band_names } = layer.image
  const [draft, setDraft] = useState(() => draftOf(layer.settings))
  const [numbers, setNumbers] = useState<Record<number, BandNumbers>>({})
  // The texts of the fields that were typed in, but are not applied.
  const [typed, setTyped] = useState<Record<string, string>>({})
  const [message, setMessage] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const running = useRef<AbortController | null>(null)
  const first = useRef<HTMLSelectElement>(null)

  useEffect(() => first.current!.focus(), [])

  // A closed panel changes nothing: its layer can be gone.
  useEffect(() => () => running.current?.abort(), [])

  // For a display that is already on the map, only for the message about a band
  // with one value. A failure says nothing: the map has the display.
  const [opened] = useState(draft.bands)
  useEffect(() => {
    const controller = new AbortController()
    for (const band of new Set(opened)) {
      getBand(id, band, controller.signal).then(
        (got) => setNumbers((old) => ({ ...old, [band]: got })),
        () => {},
      )
    }
    return () => controller.abort()
  }, [id, opened])

  // Cancels the running request, and shows the new settings on the map.
  async function apply(next: Draft) {
    running.current?.abort()
    setDraft(next)
    setTyped({})
    setMessage(null)
    const { type, bands, range } = next
    setLoading(type !== 'automatic')
    if (type === 'automatic') return onChange({ type }, null)

    const controller = new AbortController()
    running.current = controller
    const { signal } = controller
    try {
      const unique = [...new Set(bands)]
      const got = await Promise.all(
        unique.map((band) => numbers[band] ?? getBand(id, band, signal)),
      )
      if (signal.aborted) return
      const known = Object.fromEntries(unique.map((band, i) => [band, got[i]]))
      setNumbers((old) => ({ ...old, ...known }))
      const ranges = bands.map((band, i) =>
        range === 'fixed'
          ? (next.ranges[i] ?? rangeOf('percent', known[band]))
          : rangeOf(range, known[band]),
      )
      setDraft({ ...next, ranges })
      const settings: Settings =
        type === 'rgb'
          ? { type, bands: bands as [number, number, number], range, ranges }
          : { type, band: bands[0], range, ranges }
      const display = await getDisplay(id, queryOf(settings), signal)
      if (signal.aborted) return
      setLoading(false)
      onChange(settings, display)
    } catch (error) {
      if (signal.aborted) return
      setLoading(false)
      // The server's own text only says more for a band without values.
      setMessage(
        error instanceof ApiError && error.status === 422
          ? error.message
          : 'This display could not be made. Please try again.',
      )
    }
  }

  function chooseType(type: Draft['type']) {
    if (type === 'automatic') return apply(automatic)
    const start = startBands(layer.image)
    const bands = type === 'rgb' ? start : [start[0]]
    apply({ type, bands, range: 'percent', ranges: bands.map(() => null) })
  }

  function chooseRange(range: RangeMode) {
    // Fixed keeps the numbers that are shown.
    const ranges = range === 'fixed' ? draft.ranges : draft.ranges.map(() => null)
    apply({ ...draft, range, ranges })
  }

  function chooseBand(channel: number, band: number) {
    apply({
      ...draft,
      bands: draft.bands.map((old, i) => (i === channel ? band : old)),
      ranges: draft.ranges.map((old, i) => (i === channel && draft.range !== 'fixed' ? null : old)),
    })
  }

  // A field was left, or got Enter.
  function commit(channel: number, end: number) {
    const range = draft.ranges[channel]
    const key = `${channel}-${end}`
    if (!range || typed[key] === undefined) return
    const numberOf = (text: string | undefined) =>
      text?.trim() && Number.isFinite(Number(text)) ? Number(text) : null
    const pair = range.map((old, i) => numberOf(typed[`${channel}-${i}`]) ?? old) as [
      number,
      number,
    ]
    const same = pair[0] === range[0] && pair[1] === range[1]
    if (!same && pair[0] < pair[1]) {
      const ranges = draft.ranges.map((old, i) => (i === channel ? pair : old))
      apply({ ...draft, range: 'fixed', ranges })
      return
    }
    // An empty or wrong text goes back to the last good number. Two numbers in
    // the wrong order stay, so that the other one can be changed too.
    const gone = same ? [`${channel}-0`, `${channel}-1`] : numberOf(typed[key]) === null ? [key] : []
    setTyped((old) => Object.fromEntries(Object.entries(old).filter(([k]) => !gone.includes(k))))
    if (!same) setMessage(WRONG_ORDER)
    else if (message === WRONG_ORDER) setMessage(null)
  }

  const bandSelect = (channel: number, text: string) => (
    <label className={row}>
      <span className={caption}>Band</span>
      <select
        className={control}
        aria-label={text}
        value={draft.bands[channel]}
        onChange={(event) => chooseBand(channel, Number(event.target.value))}
      >
        {Array.from({ length: band_count }, (_, i) => (
          <option key={i} value={i + 1}>
            {band_names[i] ? `${i + 1} (${band_names[i]})` : i + 1}
          </option>
        ))}
      </select>
    </label>
  )

  const fields = (channel: number, colour?: string) => (
    <div className="flex gap-2">
      {ENDS.map(([short, long], end) => {
        const key = `${channel}-${end}`
        const range = draft.ranges[channel]
        return (
          <label key={short} className={`${row} min-w-0 flex-1`}>
            <span className={end === 0 ? caption : 'flex-none text-muted'}>{short}</span>
            <input
              type="text"
              className={`${control} tabular-nums`}
              aria-label={colour ? `${colour} ${long}` : short}
              value={typed[key] ?? (range ? String(range[end]) : '')}
              readOnly={!range}
              onChange={(event) => setTyped((old) => ({ ...old, [key]: event.target.value }))}
              onBlur={() => commit(channel, end)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') commit(channel, end)
              }}
            />
          </label>
        )
      })}
    </div>
  )

  const rangeSelect = (
    <Choice label="Range" value={draft.range} onValue={(v) => chooseRange(v as RangeMode)}>
      <option value="percent">2–98%</option>
      <option value="minmax">Min–max</option>
      <option value="stddev">Mean ± 2 SD</option>
      <option value="fixed">Fixed</option>
    </Choice>
  )

  const oneValue = draft.bands.some(
    (band) => numbers[band] && numbers[band].min === numbers[band].max,
  )

  // Escape goes back, also when the focus is on the map. An open select of the
  // browser keeps the key for itself.
  useEffect(() => {
    if (hidden) return
    const back = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      // The viewer stays open.
      event.preventDefault()
      onClose()
    }
    document.addEventListener('keydown', back)
    return () => document.removeEventListener('keydown', back)
  }, [hidden, onClose])

  return (
    <div role="group" aria-label={`Display of ${name}`} className="px-3 py-2 text-[0.875rem]">
      <div className="flex items-center gap-2">
        <IconButton
          className="min-w-8 border-transparent bg-transparent text-muted pointer-coarse:min-w-11"
          aria-label="Back to the layers"
          tooltip="Back"
          onClick={onClose}
        >
          <ArrowLeft size={16} />
        </IconButton>
        <span className="min-w-0 wrap-anywhere">{name}</span>
      </div>
      <div className="mt-2 flex flex-col gap-2">
        <Choice
          ref={first}
          label="Type"
          value={draft.type}
          onValue={(v) => chooseType(v as Draft['type'])}
        >
          <option value="automatic">Automatic</option>
          <option value="rgb" disabled={band_count < 2}>
            Colour
          </option>
          <option value="grey">Grey</option>
        </Choice>
        {draft.type === 'grey' && (
          <>
            {bandSelect(0, 'Band')}
            {rangeSelect}
            {fields(0)}
          </>
        )}
        {draft.type === 'rgb' && (
          <>
            {rangeSelect}
            {CHANNELS.map((colour, channel) => (
              <fieldset key={colour} className="m-0 flex min-w-0 flex-col gap-1 border-0 p-0">
                <legend className="p-0 font-medium">{colour}</legend>
                {bandSelect(channel, `${colour} band`)}
                {fields(channel, colour)}
              </fieldset>
            ))}
          </>
        )}
        <button type="button" onClick={() => apply(automatic)}>
          Reset
        </button>
      </div>
      {/* Below the controls, so that no control moves under the pointer. */}
      {loading && (
        <p className="mb-0 text-muted" role="status">
          Loading…
        </p>
      )}
      {oneValue && <p className="mb-0 text-warning">This band has only one value.</p>}
      {message && (
        <p className="message mb-0" role="alert">
          {message}
        </p>
      )}
    </div>
  )
}
