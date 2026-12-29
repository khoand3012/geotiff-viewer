import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef, useState, type ComponentProps } from 'react'
import IconButton from '../../shared/IconButton.tsx'
import {
  automatic,
  clean,
  draftOf,
  firstColours,
  firstLight,
  isDiverging,
  startBands,
  startColour,
  type Colours,
  type Draft,
  type Light,
  type RangeMode,
} from './display.ts'
import { NO_CODES, type Layer } from './layers.ts'
import { gradient, RAMPS, type RampName } from './ramps.ts'

interface Props {
  layer: Layer
  hidden: boolean // its tab is not shown
  onChange(draft: Draft): void // to put it on the map
  onNumbers(band: number): void // to get them in the background
  onClose(): void
}

const CHANNELS = ['Red', 'Green', 'Blue']
const ENDS = [
  ['Min', 'minimum'],
  ['Max', 'maximum'],
] as const

const CLASSES = [3, 4, 5, 6, 7, 8, 9]

const WRONG_ORDER = 'The minimum must be lower than the maximum.'
const WRONG_EXAGGERATION = 'The exaggeration must be from 0.1 to 100.'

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

interface ColourInputProps {
  code: number
  value: string
  onChoose(value: string): void
}

// A colour of the browser. React's onChange comes with each move in the picker,
// the change event of the browser only when the colour is chosen. So the input
// is not controlled.
function ColourInput({ code, value, onChoose }: ColourInputProps) {
  const ref = useRef<HTMLInputElement>(null)
  useEffect(() => {
    ref.current!.value = value
  }, [value])
  useEffect(() => {
    const input = ref.current!
    const choose = () => onChoose(input.value)
    input.addEventListener('change', choose)
    return () => input.removeEventListener('change', choose)
  })
  return (
    <label className="flex min-h-8 items-center gap-2 tabular-nums pointer-coarse:min-h-11">
      <input
        ref={ref}
        type="color"
        className="h-7 w-10 flex-none cursor-pointer rounded border border-line bg-raised"
        defaultValue={value}
      />
      <span>
        <span className="sr-only">Code </span>
        {code}
      </span>
    </label>
  )
}

interface SliderProps {
  label: string
  value: number
  max: number // from 0, in steps of 1
  onChoose(value: number): void
}

// A slider with its number. As for ColourInput, only the change event of the
// browser says that it was released, or moved with a key.
function Slider({ label, value, max, onChoose }: SliderProps) {
  const ref = useRef<HTMLInputElement>(null)
  // The number under the pointer, until it is released.
  const [moved, setMoved] = useState<number | null>(null)
  // A new value also ends a move that was not released.
  const [last, setLast] = useState(value)
  if (value !== last) {
    setLast(value)
    setMoved(null)
  }
  useEffect(() => {
    ref.current!.value = String(value)
  }, [value])
  useEffect(() => {
    const input = ref.current!
    const move = () => setMoved(Number(input.value))
    const release = () => {
      setMoved(null)
      onChoose(Number(input.value))
    }
    input.addEventListener('input', move)
    input.addEventListener('change', release)
    return () => {
      input.removeEventListener('input', move)
      input.removeEventListener('change', release)
    }
  })
  return (
    <label className="flex flex-col">
      <span className="flex justify-between gap-2">
        <span className="text-muted">{label}</span>
        <span className="tabular-nums" data-testid={`${label} value`}>
          {moved ?? value}
        </span>
      </span>
      <input
        ref={ref}
        type="range"
        className="min-h-8 w-full cursor-pointer accent-accent pointer-coarse:min-h-11"
        aria-label={label}
        min={0}
        max={max}
        step={1}
        defaultValue={value}
      />
    </label>
  )
}

// The settings of the display of one layer, in place of the list of layers.
export default function DisplayPanel({ layer, hidden, onChange, onNumbers, onClose }: Props) {
  const { original_name: name, band_count, band_names } = layer.image
  // The last settings with a typed number. After a failure, its field keeps it.
  const [kept, setKept] = useState<Draft | null>(null)
  // The texts of the fields that were typed in, but are not applied.
  const [typed, setTyped] = useState<Record<string, string>>({})
  // Why a typed number is not sent.
  const [wrong, setWrong] = useState<string | null>(null)
  const first = useRef<HTMLSelectElement>(null)

  useEffect(() => first.current!.focus(), [])

  // After another failed change, the controls show the display of the map, so
  // that the same choice can be made again.
  const failed = layer.failure !== null ? kept : null
  const mapped = draftOf(layer.settings)
  // Of the light, only the typed number stays: a slider can have moved while the
  // map still had the old light.
  const shown =
    failed?.light && mapped.light
      ? { ...failed, light: { ...mapped.light, z: failed.light.z } }
      : failed
  const draft = layer.pending ?? shown ?? mapped

  // Codes and hillshade show one band. Coming from Automatic or Colour, it is
  // the first: an alpha band is not the first in a normal file.
  const single = draft.type !== 'automatic' && draft.type !== 'rgb'
  const oneBand = single ? draft.bands[0] : 1
  const codes = layer.numbers[oneBand]?.codes
  // Asked for when the panel opens and for another band, to know whether "Codes"
  // can be chosen.
  const askNumbers = useRef(onNumbers)
  useEffect(() => {
    askNumbers.current = onNumbers
  })
  useEffect(() => askNumbers.current(oneBand), [oneBand])

  const chosenFor = (band: number) => layer.codeColours?.[band] ?? {}
  const codesDraft = (band: number): Draft => ({
    type: 'codes',
    bands: [band],
    range: 'percent',
    ranges: [],
    changed: chosenFor(band),
  })
  const hillshadeDraft = (band: number): Draft => ({
    type: 'hillshade',
    bands: [band],
    range: 'percent',
    ranges: [],
    light: layer.light ?? firstLight,
  })

  function apply(next: Draft, fromNumber = false) {
    setKept(fromNumber ? next : null)
    setTyped({})
    setWrong(null)
    onChange(next)
  }

  // The number of a typed text, or null when it is none.
  const numberOf = (text: string | undefined) =>
    text?.trim() && Number.isFinite(Number(text)) ? Number(text) : null

  const colours = draft.colours ?? firstColours
  const light = draft.light ?? firstLight

  // Only a fixed range stays when what it was calculated from changes.
  const keptRanges = () => (draft.range === 'fixed' ? draft.ranges : draft.ranges.map(() => null))

  function chooseType(type: Draft['type']) {
    if (type === 'automatic') return apply(automatic)
    if (type === 'codes') return apply(codesDraft(oneBand))
    if (type === 'hillshade') return apply(hillshadeDraft(oneBand))
    const next = type === 'ramp' ? firstColours : undefined
    // Grey and a colour ramp show one band, which stays with its range. Codes
    // and hillshade have a band and no range.
    if (type !== 'rgb' && single) {
      const ranges = draft.ranges.length ? keptRanges() : [null]
      return apply({ type, bands: draft.bands, range: draft.range, ranges, colours: next })
    }
    const start = startBands(layer.image)
    const bands = type === 'rgb' ? start : [start[0]]
    apply({ type, bands, range: 'percent', ranges: bands.map(() => null), colours: next })
  }

  function chooseColours(part: Partial<Colours>) {
    const next = { ...colours, ...part }
    // A diverging ramp has its own range around the middle value.
    const moved =
      isDiverging(next.ramp) !== isDiverging(colours.ramp) || next.middle !== colours.middle
    apply(
      { ...draft, colours: next, ranges: moved ? keptRanges() : draft.ranges },
      part.middle !== undefined,
    )
  }

  // The field of the middle value was left, or got Enter or Escape.
  function commitMiddle(enter = false) {
    // Enter also sends the same number again after a failure.
    const again = enter && layer.failure !== null
    if (typed.middle === undefined && !again) return
    const middle = numberOf(typed.middle) ?? colours.middle
    if (middle !== colours.middle || again) return chooseColours({ middle })
    setTyped((old) => Object.fromEntries(Object.entries(old).filter(([k]) => k !== 'middle')))
  }

  function chooseLight(part: Partial<Light>, fromNumber = false) {
    apply({ ...draft, light: { ...light, ...part } }, fromNumber)
  }

  // The field of the exaggeration was left, or got Enter or Escape.
  function commitExaggeration(enter = false) {
    // Enter also sends the same number again after a failure.
    const again = enter && layer.failure !== null
    if (typed.z === undefined && !again) return
    const z = numberOf(typed.z) ?? light.z
    if (z !== light.z || again) {
      // A number out of range stays in its field, to be corrected.
      if (z >= 0.1 && z <= 100) chooseLight({ z }, true)
      else setWrong(WRONG_EXAGGERATION)
      return
    }
    setTyped((old) => Object.fromEntries(Object.entries(old).filter(([k]) => k !== 'z')))
    setWrong(null)
  }

  function chooseRange(range: RangeMode) {
    // Fixed keeps the numbers that are shown.
    const ranges = range === 'fixed' ? draft.ranges : draft.ranges.map(() => null)
    apply({ ...draft, range, ranges })
  }

  function chooseBand(channel: number, band: number) {
    if (draft.type === 'codes') return apply(codesDraft(band))
    apply({
      ...draft,
      bands: draft.bands.map((old, i) => (i === channel ? band : old)),
      ranges: draft.ranges.map((old, i) => (i === channel && draft.range !== 'fixed' ? null : old)),
    })
  }

  // A field was left, or got Enter or Escape.
  function commit(channel: number, end: number, enter = false) {
    const range = draft.ranges[channel]
    const key = `${channel}-${end}`
    // Enter also sends the same numbers again after a failure.
    const again = enter && layer.failure !== null
    if (!range || (typed[key] === undefined && !again)) return
    const pair = range.map((old, i) => numberOf(typed[`${channel}-${i}`]) ?? old) as [
      number,
      number,
    ]
    const same = pair[0] === range[0] && pair[1] === range[1]
    if (!same && pair[0] < pair[1]) {
      const ranges = draft.ranges.map((old, i) => (i === channel ? pair : old))
      apply({ ...draft, range: 'fixed', ranges }, true)
      return
    }
    if (same && again) return apply(draft, true)
    // An empty or wrong text goes back to the last good number. Two numbers in
    // the wrong order stay, so that the other one can be changed too.
    const gone = same ? [`${channel}-0`, `${channel}-1`] : numberOf(typed[key]) === null ? [key] : []
    setTyped((old) => Object.fromEntries(Object.entries(old).filter(([k]) => !gone.includes(k))))
    setWrong(same ? null : WRONG_ORDER)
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
                // Escape also goes back. Like a click on "←", it applies first.
                if (event.key === 'Enter') commit(channel, end, true)
                if (event.key === 'Escape') commit(channel, end)
              }}
            />
          </label>
        )
      })}
    </div>
  )

  const codeList = codes && (
    <ul className="relative m-0 max-h-64 list-none overflow-y-auto p-1">
      {codes.map((code, i) => (
        <li key={`${oneBand}:${code}`}>
          <ColourInput
            code={code}
            value={draft.changed?.[code] ?? startColour(i)}
            onChoose={(colour) =>
              apply({ ...draft, changed: { ...draft.changed, [code]: colour } })
            }
          />
        </li>
      ))}
    </ul>
  )

  const rangeSelect = (
    <Choice label="Range" value={draft.range} onValue={(v) => chooseRange(v as RangeMode)}>
      <option value="percent">2–98%</option>
      <option value="minmax">Min–max</option>
      <option value="stddev">Mean ± 2 SD</option>
      <option value="fixed">Fixed</option>
    </Choice>
  )

  const strip = RAMPS[colours.ramp].split(' ')
  const rampControls = (
    <>
      <Choice
        label="Ramp"
        value={colours.ramp}
        onValue={(v) => chooseColours({ ramp: v as RampName })}
      >
        {Object.keys(RAMPS).map((ramp) => (
          <option key={ramp}>{ramp}</option>
        ))}
      </Choice>
      {/* A list of the browser cannot show colours. */}
      <span
        aria-hidden="true"
        data-testid="ramp-strip"
        className="ml-14 h-3 rounded-sm"
        style={{ backgroundImage: gradient(colours.reverse ? strip.toReversed() : strip) }}
      />
      <label className="flex min-h-8 items-center gap-2 pointer-coarse:min-h-11">
        <input
          type="checkbox"
          className="size-4 flex-none accent-accent"
          checked={colours.reverse}
          onChange={(event) => chooseColours({ reverse: event.target.checked })}
        />
        Reverse
      </label>
      <Choice
        label="Steps"
        value={colours.classes}
        onValue={(v) => chooseColours({ classes: Number(v) })}
      >
        <option value={0}>Smooth</option>
        {CLASSES.map((count) => (
          <option key={count} value={count}>
            {count} classes
          </option>
        ))}
      </Choice>
      {colours.classes > 0 && (
        <Choice
          label="Method"
          value={colours.mode}
          onValue={(v) => chooseColours({ mode: v as Colours['mode'] })}
        >
          <option value="equal">Equal intervals</option>
          <option value="quantile">Quantiles</option>
        </Choice>
      )}
      {isDiverging(colours.ramp) && (
        <label className={row}>
          <span className={caption}>Middle</span>
          <input
            type="text"
            className={`${control} tabular-nums disabled:text-muted`}
            aria-label="Middle value"
            // A fixed range has the middle that its numbers give.
            value={
              draft.range === 'fixed' && draft.ranges[0]
                ? String(clean(draft.ranges[0][0] / 2 + draft.ranges[0][1] / 2))
                : (typed.middle ?? String(colours.middle))
            }
            // The numbers of a fixed range are used as they are.
            disabled={draft.range === 'fixed'}
            onChange={(event) => setTyped((old) => ({ ...old, middle: event.target.value }))}
            onBlur={() => commitMiddle()}
            onKeyDown={(event) => {
              if (event.key === 'Enter') commitMiddle(true)
              if (event.key === 'Escape') commitMiddle()
            }}
          />
        </label>
      )}
    </>
  )

  const lightControls = (
    <>
      <Slider
        label="Direction"
        value={light.azimuth}
        max={360}
        onChoose={(azimuth) => chooseLight({ azimuth })}
      />
      <Slider
        label="Height"
        value={light.altitude}
        max={90}
        onChoose={(altitude) => chooseLight({ altitude })}
      />
      <label className={row}>
        <span className="flex-none text-muted">Exaggeration</span>
        <input
          type="text"
          className={`${control} tabular-nums`}
          value={typed.z ?? String(light.z)}
          onChange={(event) => setTyped((old) => ({ ...old, z: event.target.value }))}
          onBlur={() => commitExaggeration()}
          onKeyDown={(event) => {
            if (event.key === 'Enter') commitExaggeration(true)
            if (event.key === 'Escape') commitExaggeration()
          }}
        />
      </label>
    </>
  )

  const oneValue = draft.bands.some(
    (band) => layer.numbers[band] && layer.numbers[band].min === layer.numbers[band].max,
  )

  const message = wrong ?? layer.failure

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
          <option value="ramp">Colour ramp</option>
          {/* The reason is in the option, so that no control moves when the
              numbers arrive. */}
          <option value="codes" disabled={!codes}>
            {codes === null ? `Codes (${NO_CODES})` : 'Codes'}
          </option>
          <option value="hillshade">Hillshade</option>
        </Choice>
        {(draft.type === 'grey' || draft.type === 'ramp') && (
          <>
            {bandSelect(0, 'Band')}
            {rangeSelect}
            {fields(0)}
          </>
        )}
        {draft.type === 'ramp' && rampControls}
        {draft.type === 'codes' && (
          <>
            {bandSelect(0, 'Band')}
            {codeList}
          </>
        )}
        {draft.type === 'hillshade' && (
          <>
            {bandSelect(0, 'Band')}
            {lightControls}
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
        <button type="button" onClick={() => apply({ ...automatic, reset: true })}>
          Reset
        </button>
      </div>
      {/* Below the controls, so that no control moves under the pointer. The
          status stays in the page, so that screen readers read a new text. */}
      <p className="mb-0 empty:m-0" role="status">
        {layer.pending && <span className="block text-muted">Loading…</span>}
        {oneValue && <span className="block text-warning">This band has only one value.</span>}
      </p>
      {message && (
        <p className="message mb-0" role="alert">
          {message}
        </p>
      )}
    </div>
  )
}
