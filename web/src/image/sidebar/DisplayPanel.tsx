import { ArrowLeft } from 'lucide-react'
import { useEffect, useId, useRef, useState, type ComponentProps } from 'react'
import ConfirmDialog from '../../shared/ConfirmDialog.tsx'
import IconButton from '../../shared/IconButton.tsx'
import {
  automatic,
  clean,
  draftOf,
  firstColours,
  firstLight,
  isDiverging,
  rangeFor,
  sameChange,
  sameDraft,
  startBands,
  startColour,
  type Change,
  type Colours,
  type Draft,
  type Light,
  type RangeMode,
} from './display.ts'
import { NO_CODES, type Layer } from './layers.ts'
import { gradient, RAMPS, type RampName } from './ramps.ts'
import RenderingControls from './RenderingControls.tsx'
import { firstRendering, sameRendering, type Rendering } from './rendering.ts'
import Slider from './Slider.tsx'

interface Props {
  layer: Layer
  hidden: boolean // its tab is not shown
  onApply(change: Change): void // to put it on the map
  onReset(): void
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

// A colour of the browser.
function ColourInput({ code, value, onChoose }: ColourInputProps) {
  return (
    <label className="flex min-h-8 items-center gap-2 tabular-nums pointer-coarse:min-h-11">
      <input
        type="color"
        className="h-7 w-10 flex-none cursor-pointer rounded border border-line bg-raised"
        value={value}
        onChange={(event) => onChoose(event.target.value)}
      />
      <span>
        <span className="sr-only">Code </span>
        {code}
      </span>
    </label>
  )
}

// The number of a typed text, or null when it is none.
const numberOf = (text: string | undefined) =>
  text?.trim() && Number.isFinite(Number(text)) ? Number(text) : null

// Only a fixed range stays when what it was calculated from changes.
const keptRanges = (draft: Draft) =>
  draft.range === 'fixed' ? draft.ranges : draft.ranges.map(() => null)

function withColours(draft: Draft, part: Partial<Colours>): Draft {
  const colours = draft.colours ?? firstColours
  const next = { ...colours, ...part }
  // A diverging ramp has its own range around the middle value.
  const moved =
    isDiverging(next.ramp) !== isDiverging(colours.ramp) || next.middle !== colours.middle
  return { ...draft, colours: next, ranges: moved ? keptRanges(draft) : draft.ranges }
}

// What the typed texts of one setting give: a new draft, or else why they give
// none and which of them go.
interface Reading {
  draft?: Draft
  wrong?: string
  gone?: string[]
}

// The settings of the display of one layer, in place of the list of layers. The
// map changes only with "Apply" and "Reset".
export default function DisplayPanel({
  layer,
  hidden,
  onApply,
  onReset,
  onNumbers,
  onClose,
}: Props) {
  const { original_name: name, band_count, band_names } = layer.image
  // The choices since the last "Apply".
  const [choices, setChoices] = useState<Change | null>(null)
  // The last change that was loading. After a failure, the controls keep it.
  const [sent, setSent] = useState(layer.pending)
  if (layer.pending && layer.pending !== sent) setSent(layer.pending)
  // The texts of the fields that were typed in, but are not taken yet.
  const [typed, setTyped] = useState<Record<string, string>>({})
  // Why a typed number is not taken.
  const [wrong, setWrong] = useState<string | null>(null)
  const [question, setQuestion] = useState<'reset' | 'discard' | null>(null)
  // A hidden window that is still modal would block the page.
  if (hidden && question) setQuestion(null)
  const first = useRef<HTMLSelectElement>(null)
  const heading = useId()
  const renderingHeading = useId()

  useEffect(() => first.current!.focus(), [])

  const mapped: Change = {
    draft: draftOf(layer.settings),
    rendering: layer.rendering,
    codeColours: layer.codeColours,
    light: layer.light,
  }
  const shown = choices ?? layer.pending ?? (layer.failure !== null ? sent : null) ?? mapped
  const { draft } = shown

  // Codes and hillshade show one band. Coming from Automatic or Colour, it is
  // the first: an alpha band is not the first in a normal file.
  const single = draft.type !== 'automatic' && draft.type !== 'rgb'
  const oneBand = single ? draft.bands[0] : 1
  const codes = layer.numbers[oneBand]?.codes
  // Asked for when the panel opens and for another band: to know whether "Codes"
  // can be chosen, and for the numbers in the fields.
  const wanted = [...new Set(draft.type === 'rgb' ? [oneBand, ...draft.bands] : [oneBand])].join()
  const askNumbers = useRef(onNumbers)
  useEffect(() => {
    askNumbers.current = onNumbers
  })
  useEffect(() => {
    for (const band of wanted.split(',')) askNumbers.current(Number(band))
  }, [wanted])

  const chosenFor = (band: number) => shown.codeColours?.[band] ?? {}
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
    light: shown.light ?? firstLight,
  })

  const changeOf = (next: Draft): Change => ({
    draft: next,
    rendering: shown.rendering,
    codeColours:
      next.type === 'codes'
        ? { ...shown.codeColours, [next.bands[0]]: next.changed ?? {} }
        : shown.codeColours,
    light: next.light ?? shown.light,
  })

  function choose(next: Draft) {
    setChoices(changeOf(next))
    setTyped({})
    setWrong(null)
  }

  // Not with choose(): a typed text and its message stay while a slider moves.
  const chooseRendering = (rendering: Rendering) => setChoices({ ...shown, rendering })

  const colours = draft.colours ?? firstColours
  const light = draft.light ?? firstLight

  // The numbers in the fields of one band, or null when they are not known.
  function shownRange(of: Draft, channel: number): [number, number] | null {
    const numbers = layer.numbers[of.bands[channel]]
    return numbers ? rangeFor(of, channel, numbers) : (of.ranges[channel] ?? null)
  }

  function readRange(of: Draft, channel: number): Reading | null {
    const keys = [`${channel}-0`, `${channel}-1`]
    const range = shownRange(of, channel)
    if (!range || keys.every((key) => typed[key] === undefined)) return null
    const pair = range.map((old, end) => numberOf(typed[keys[end]]) ?? old) as [number, number]
    if (pair[0] === range[0] && pair[1] === range[1]) return { gone: keys }
    if (pair[0] < pair[1]) {
      // The other colours keep the numbers that are shown.
      const ranges = of.bands.map((_, i) => (i === channel ? pair : shownRange(of, i)))
      return { draft: { ...of, range: 'fixed', ranges } }
    }
    // An empty or wrong text goes back to the last good number. Two numbers in
    // the wrong order stay, so that the other one can be changed too.
    const gone = keys.filter((key) => typed[key] !== undefined && numberOf(typed[key]) === null)
    return { wrong: WRONG_ORDER, gone }
  }

  function readMiddle(of: Draft): Reading | null {
    if (typed.middle === undefined) return null
    const old = (of.colours ?? firstColours).middle
    const middle = numberOf(typed.middle) ?? old
    return middle === old ? { gone: ['middle'] } : { draft: withColours(of, { middle }) }
  }

  function readExaggeration(of: Draft): Reading | null {
    if (typed.z === undefined) return null
    const old = of.light ?? firstLight
    const z = numberOf(typed.z) ?? old.z
    if (z === old.z) return { gone: ['z'] }
    // A number out of range stays in its field, to be corrected.
    return z >= 0.1 && z <= 100 ? { draft: { ...of, light: { ...old, z } } } : { wrong: WRONG_EXAGGERATION }
  }

  // A field was left, or got Enter.
  function take(reading: Reading | null) {
    // The window of a question takes the focus. The texts must stay for "Cancel".
    if (question || !reading) return
    if (reading.draft) return choose(reading.draft)
    const gone = reading.gone ?? []
    setTyped((old) => Object.fromEntries(Object.entries(old).filter(([k]) => !gone.includes(k))))
    setWrong(reading.wrong ?? null)
  }

  // The draft with the typed numbers, which "Apply" sends. So one click is
  // enough for a number that is still being typed.
  let complete = draft
  let complaint = false
  for (const read of [
    readMiddle,
    ...draft.bands.map((_, channel) => (of: Draft) => readRange(of, channel)),
    readExaggeration,
  ]) {
    const reading = read(complete)
    if (reading?.draft) complete = reading.draft
    if (reading?.wrong) complaint = true
  }
  const next = complete === draft ? shown : changeOf(complete)
  // What "Apply" changes.
  const applied = layer.pending ?? mapped
  const usable = !complaint && !sameChange(next, applied)

  // Is a typed text another one than the number of its field?
  const edited = Object.entries(typed).some(([key, text]) => {
    const [channel, end] = key.split('-').map(Number)
    const old =
      key === 'z' ? light.z : key === 'middle' ? colours.middle : shownRange(draft, channel)?.[end]
    return numberOf(text) !== old
  })

  function forget() {
    setChoices(null)
    setTyped({})
    setWrong(null)
  }

  function apply() {
    if (!usable) return
    forget()
    // Kept here too: a failure can come before the panel sees the change load.
    setSent(next)
    onApply(next)
  }

  function reset() {
    forget()
    setSent(null)
    onReset()
  }

  function askReset() {
    const changed =
      layer.settings.type !== 'automatic' || !sameRendering(layer.rendering, firstRendering)
    if (changed || layer.pending) setQuestion('reset')
    else reset()
  }

  function goBack() {
    if (edited || !sameChange(shown, applied)) setQuestion('discard')
    else onClose()
  }

  function chooseType(type: Draft['type']) {
    // Back to the type of the map, or of the change that is loading: its bands
    // and range come back too. Chosen colours and light stay as they are.
    // Not when Grey or a colour ramp has another band or range than the other
    // one on the map: they share them, so the choice would be lost.
    const old = applied.draft
    const oneBandRange = (of: Draft) => of.type === 'grey' || of.type === 'ramp'
    const place = ({ bands, range, ranges }: Draft): Draft => ({
      type: 'grey',
      bands,
      range,
      ranges,
    })
    const chosenHere =
      oneBandRange(draft) && oneBandRange(old) && !sameDraft(place(draft), place(old))
    if (type === old.type && !chosenHere) {
      if (type === 'codes') return choose(codesDraft(old.bands[0]))
      if (type === 'hillshade') return choose({ ...old, light: shown.light ?? old.light })
      return choose(old)
    }
    if (type === 'automatic') return choose(automatic)
    if (type === 'codes') return choose(codesDraft(oneBand))
    if (type === 'hillshade') return choose(hillshadeDraft(oneBand))
    // A ramp of the map keeps its colours.
    const next = type === 'ramp' ? (old.colours ?? firstColours) : undefined
    // Grey and a colour ramp show one band, which stays with its range. Codes
    // and hillshade have a band and no range.
    if (type !== 'rgb' && single) {
      const ranges = draft.ranges.length ? keptRanges(draft) : [null]
      return choose({ type, bands: draft.bands, range: draft.range, ranges, colours: next })
    }
    const start = startBands(layer.image)
    const bands = type === 'rgb' ? start : [start[0]]
    choose({ type, bands, range: 'percent', ranges: bands.map(() => null), colours: next })
  }

  const chooseColours = (part: Partial<Colours>) => choose(withColours(draft, part))

  const chooseLight = (part: Partial<Light>) => choose({ ...draft, light: { ...light, ...part } })

  function chooseRange(range: RangeMode) {
    // Fixed keeps the numbers that are shown.
    const ranges =
      range === 'fixed'
        ? draft.bands.map((_, channel) => shownRange(draft, channel))
        : draft.ranges.map(() => null)
    choose({ ...draft, range, ranges })
  }

  function chooseBand(channel: number, band: number) {
    if (draft.type === 'codes') return choose(codesDraft(band))
    choose({
      ...draft,
      bands: draft.bands.map((old, i) => (i === channel ? band : old)),
      ranges: draft.ranges.map((old, i) => (i === channel && draft.range !== 'fixed' ? null : old)),
    })
  }

  function chooseColour(code: number, index: number, colour: string) {
    const changed = { ...draft.changed, [code]: colour }
    // The start colour is no change.
    if (colour === startColour(index)) delete changed[code]
    choose({ ...draft, changed })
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
        const range = shownRange(draft, channel)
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
              onBlur={() => take(readRange(draft, channel))}
              onKeyDown={(event) => {
                if (event.key === 'Enter') take(readRange(draft, channel))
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
            onChoose={(colour) => chooseColour(code, i, colour)}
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
  const fixedRange = draft.range === 'fixed' ? shownRange(draft, 0) : null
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
              fixedRange
                ? String(clean(fixedRange[0] / 2 + fixedRange[1] / 2))
                : (typed.middle ?? String(colours.middle))
            }
            // The numbers of a fixed range are used as they are.
            disabled={draft.range === 'fixed'}
            onChange={(event) => setTyped((old) => ({ ...old, middle: event.target.value }))}
            onBlur={() => take(readMiddle(draft))}
            onKeyDown={(event) => {
              if (event.key === 'Enter') take(readMiddle(draft))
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
        min={0}
        max={360}
        step={1}
        onValue={(azimuth) => chooseLight({ azimuth })}
      />
      <Slider
        label="Height"
        value={light.altitude}
        min={0}
        max={90}
        step={1}
        onValue={(altitude) => chooseLight({ altitude })}
      />
      <label className={row}>
        <span className="flex-none text-muted">Exaggeration</span>
        <input
          type="text"
          className={`${control} tabular-nums`}
          value={typed.z ?? String(light.z)}
          onChange={(event) => setTyped((old) => ({ ...old, z: event.target.value }))}
          onBlur={() => take(readExaggeration(draft))}
          onKeyDown={(event) => {
            if (event.key === 'Enter') take(readExaggeration(draft))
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
  // browser keeps the key for itself, and so does the window of a question.
  useEffect(() => {
    if (hidden || question) return
    const back = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented) return
      // The viewer stays open.
      event.preventDefault()
      goBack()
    }
    document.addEventListener('keydown', back)
    return () => document.removeEventListener('keydown', back)
  })

  return (
    // It fills the sidebar, so that the buttons are always at its bottom and do
    // not move when a message appears as a field is left.
    <div
      role="group"
      aria-label={`Display of ${name}`}
      className="flex grow flex-col px-3 pt-2 text-[0.875rem]"
    >
      <div className="flex items-center gap-2">
        <IconButton
          className="min-w-8 border-transparent bg-transparent text-muted pointer-coarse:min-w-11"
          aria-label="Back to the layers"
          tooltip="Back"
          onClick={goBack}
        >
          <ArrowLeft size={16} />
        </IconButton>
        <span className="min-w-0 wrap-anywhere">{name}</span>
      </div>
      {/* The margin keeps a focused control above the buttons when the browser
          scrolls to it. */}
      <section aria-labelledby={heading} className="mt-2 mb-2 flex flex-col gap-2 **:scroll-mb-32">
        <h2 id={heading} className="m-0 text-[0.875rem] font-semibold">
          Band rendering
        </h2>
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
      </section>
      <section
        aria-labelledby={renderingHeading}
        className="mb-2 flex flex-col gap-2 **:scroll-mb-32"
      >
        <h2 id={renderingHeading} className="m-0 text-[0.875rem] font-semibold">
          Layer rendering
        </h2>
        <RenderingControls rendering={shown.rendering} onRendering={chooseRendering} />
      </section>
      <div className="sticky bottom-0 -mx-3 mt-auto flex flex-col border-t border-t-line bg-surface px-3 py-2">
        {/* Above the buttons, which do not move then. The status stays in the
            page, so that screen readers read a new text. */}
        <p className="m-0" role="status">
          {layer.pending && <span className="mb-2 block text-muted">Loading…</span>}
          {oneValue && (
            <span className="mb-2 block text-warning">This band has only one value.</span>
          )}
        </p>
        {message && (
          <p className="message m-0 mb-2" role="alert">
            {message}
          </p>
        )}
        {/* Not `disabled`: it keeps the focus, and takes the click that follows
            the typing of a number. */}
        <button
          type="button"
          className={
            usable
              ? 'border-transparent bg-accent font-semibold text-on-accent hover:bg-accent-hover'
              : 'cursor-default border-line text-disabled hover:border-line'
          }
          aria-disabled={!usable}
          onClick={apply}
        >
          Apply
        </button>
        <button type="button" className="mt-2" onClick={askReset}>
          Reset
        </button>
      </div>
      {question === 'reset' && (
        <ConfirmDialog
          question="Reset the display of this layer?"
          action="Reset"
          onConfirm={() => {
            setQuestion(null)
            reset()
          }}
          onCancel={() => setQuestion(null)}
        />
      )}
      {question === 'discard' && (
        <ConfirmDialog
          question="Discard the changes that are not applied?"
          action="Discard"
          onConfirm={onClose}
          onCancel={() => setQuestion(null)}
        />
      )}
    </div>
  )
}
