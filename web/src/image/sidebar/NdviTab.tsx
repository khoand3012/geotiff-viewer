import { ChevronDown, ChevronRight, Scan, X } from 'lucide-react'
import { useId, useRef, useState } from 'react'
import type { Ndvi } from '../../shared/api.ts'
import IconButton from '../../shared/IconButton.tsx'
import { withColour, type ClassColours } from './classColours.ts'
import ColourPopup from './ColourPopup.tsx'
import type { Layer } from './layers.ts'
import { BANDS_FAILED, bandsInUse, type Parcels, type Result, type Shape } from './parcels.ts'
import Slider from './Slider.tsx'
import Swatch from './Swatch.tsx'

export interface Props {
  layers: Layer[] // top first
  parcels: Parcels
  mapReady: boolean
  drawing: boolean
  colours: { on: boolean; opacity: number } // of the parcels on the map, in percent
  onColours(colours: Props['colours']): void
  classColours: ClassColours // those that the user chose
  onClassColours(colours: ClassColours): void
  hidden?: boolean // the tab or the sidebar
  onDraw(): void
  onCancelDrawing(): void
  onZoomParcel(id: number): void
}

// From the lowest NDVI: below 0, below 0.2, below 0.5, and from 0.5.
const CLASSES = [
  'Water',
  'Bare soil, buildings or cloud',
  'Thin or stressed plants',
  'Dense plants',
]
const classOf = (ndvi: number) => CLASSES[ndvi < 0 ? 0 : ndvi < 0.2 ? 1 : ndvi < 0.5 ? 2 : 3]

const share = (part: number) => (part > 0 && part < 0.01 ? '<1%' : `${Math.round(part * 100)}%`)

function hectares(squareMetres: number): string {
  const ha = squareMetres / 10_000
  return `${ha.toFixed(ha < 10 ? 2 : 1)} ha`
}

const control =
  'min-h-10 w-full min-w-0 rounded-lg border border-line bg-raised px-2 text-ink pointer-coarse:min-h-11'
const primary = 'border-transparent bg-accent font-semibold text-on-accent hover:bg-accent-hover'
// Not `disabled`: it keeps the focus.
const unusable = 'cursor-default border-line text-disabled hover:border-line'
const iconButton = 'min-w-8 border-transparent bg-transparent text-muted pointer-coarse:min-w-11'

// The tab "NDVI": the image and its bands, "Draw a parcel" and the parcels.
export default function NdviTab({
  layers,
  parcels,
  mapReady,
  drawing,
  colours,
  onColours,
  classColours,
  onClassColours,
  hidden,
  onDraw,
  onCancelDrawing,
  onZoomParcel,
}: Props) {
  const { chosen, bands } = parcels
  const help = useId()
  const popupId = useId()
  const colourSwitch = useRef<HTMLInputElement>(null)
  // The class whose colour is chosen, and the button that was pressed.
  const [picking, setPicking] = useState<Picking | null>(null)
  if (picking && hidden) setPicking(null)

  function pick(next: Picking) {
    // A second press on the same button closes the popup.
    setPicking((now) => (now?.opener === next.opener ? null : next))
  }

  const answer = typeof bands?.answer === 'object' ? bands.answer : null
  const names = chosen?.image.band_names ?? []
  const { red = null, nir = null } = bands ?? {}
  // The fields show other bands than those that are calculated with.
  const unused = answer !== null && !bandsInUse(bands!)

  // Why the chosen layer cannot be measured now: it can be added again.
  const why = chosen && parcels.reasonOf(chosen)

  let reason: string | null = null
  if (!chosen) reason = parcels.waiting ? 'Loading…' : 'No layer can be measured.'
  else if (why) reason = why
  else if (!mapReady) reason = 'The map is not ready.'
  else if (!bandsInUse(bands!)) reason = 'Choose the bands first.'
  const below = drawing ? 'Click the corners. Double-click to finish.' : reason

  const bandSelect = (label: string, which: 'red' | 'nir', value: number | null) => (
    <label className="flex min-w-0 flex-1 flex-col gap-1">
      <span className="text-muted">{label}</span>
      <select
        className={control}
        value={value ?? ''}
        disabled={drawing}
        onChange={(event) => parcels.pickBand(which, Number(event.target.value))}
      >
        {/* The empty field, which cannot be chosen again. */}
        <option value="" disabled hidden></option>
        {answer!.bands.map((band) => (
          <option key={band} value={band}>
            {names[band - 1] ? `${band} (${names[band - 1]})` : band}
          </option>
        ))}
      </select>
    </label>
  )

  return (
    <div className="flex flex-col gap-2 px-3 py-2 text-[0.875rem]">
      <label className="flex flex-col gap-1">
        <span className="text-muted">Image</span>
        <select
          className={control}
          value={chosen?.image.id ?? ''}
          disabled={drawing}
          onChange={(event) => parcels.choose(event.target.value)}
        >
          {/* Else the browser shows a layer as chosen while none is. */}
          <option value="" disabled hidden></option>
          {layers.map((layer) => {
            const why = parcels.reasonOf(layer)
            const name = layer.image.original_name
            return (
              <option key={layer.image.id} value={layer.image.id} disabled={why !== null}>
                {why === null ? name : `${name} (${why})`}
              </option>
            )
          })}
        </select>
      </label>
      {parcels.failed && (
        <>
          <p className="message m-0" role="alert">
            {BANDS_FAILED}
          </p>
          <button type="button" onClick={parcels.retryBands}>
            Try again
          </button>
        </>
      )}
      {answer && (
        <div className="flex gap-2">
          {bandSelect('Red', 'red', red)}
          {bandSelect('Near infrared', 'nir', nir)}
        </div>
      )}
      {unused && (
        <>
          <p className="m-0 text-warning">Check that these are the red and near infrared bands.</p>
          <button
            type="button"
            className={red && nir && !drawing ? primary : unusable}
            aria-disabled={drawing || !(red && nir)}
            onClick={() => {
              if (!drawing) parcels.useBands()
            }}
          >
            Use these bands
          </button>
        </>
      )}
      <p className="m-0 text-[0.75rem] text-muted">
        Cloud counts as bare soil and lowers the score.
      </p>
      <button
        type="button"
        className={drawing ? undefined : reason ? unusable : primary}
        aria-disabled={!drawing && reason !== null}
        aria-describedby={below ? help : undefined}
        onClick={() => {
          if (drawing) onCancelDrawing()
          else if (reason === null) onDraw()
        }}
      >
        {drawing ? 'Cancel the drawing' : 'Draw a parcel'}
      </button>
      {below && (
        <p id={help} className="m-0 text-muted">
          {below}
        </p>
      )}
      {parcels.shapes.length === 0 ? (
        <p className="m-0 text-muted">Draw a parcel to see its NDVI.</p>
      ) : (
        <>
          {/* As high as a button, also without one: a button that comes or goes
              must not move the list below, or the popup is not beside its row. */}
          <div className="flex h-10 items-center justify-between gap-2 pointer-coarse:h-11">
            <label className="flex min-h-8 items-center gap-2 pointer-coarse:min-h-11">
              <input
                ref={colourSwitch}
                type="checkbox"
                className="size-4 flex-none accent-accent"
                checked={colours.on}
                onChange={(event) => onColours({ ...colours, on: event.target.checked })}
              />
              Colour the parcels
            </label>
            {Object.keys(classColours).length > 0 && (
              <button
                type="button"
                className="flex-none px-2 whitespace-nowrap"
                onClick={() => {
                  onClassColours({})
                  // The button goes away: the focus would be lost with it.
                  colourSwitch.current!.focus()
                }}
              >
                Reset colours
              </button>
            )}
          </div>
          {colours.on && (
            <Slider
              label="Opacity"
              value={colours.opacity}
              min={0}
              max={100}
              step={1}
              text={`${colours.opacity}%`}
              onValue={(opacity) => onColours({ ...colours, opacity })}
            />
          )}
          <ul className="-mx-3 m-0 list-none border-t border-t-line p-0">
            {parcels.shapes.map((shape) => (
              <ParcelRow
                key={shape.id}
                shape={shape}
                layers={layers}
                parcels={parcels}
                coloured={colours.on}
                classColours={classColours}
                popupId={popupId}
                opener={picking?.opener}
                onPick={pick}
                onZoom={() => onZoomParcel(shape.id)}
              />
            ))}
          </ul>
        </>
      )}
      {picking && (
        <ColourPopup
          // A new one for each button, with the colour of its class.
          key={`${picking.index} ${picking.key}`}
          id={popupId}
          title={CLASSES[picking.index]}
          colour={classColours[picking.index] ?? picking.standard}
          opener={picking.opener}
          onColour={(colour) =>
            onClassColours(withColour(classColours, picking.index, colour, picking.standard))
          }
          onClose={() => setPicking((now) => (now === picking ? null : now))}
        />
      )}
    </div>
  )
}

interface Picking {
  key: string // of the button
  index: number // of the class
  standard: string // its colour from the server
  opener: HTMLElement
}

interface RowProps {
  shape: Shape
  layers: Layer[]
  parcels: Parcels
  coloured: boolean // the switch
  classColours: ClassColours
  popupId: string
  opener: HTMLElement | undefined // the button of the open popup
  onPick(picking: Picking): void
  onZoom(): void
}

function ParcelRow(props: RowProps) {
  const { shape, layers, parcels, coloured, classColours, popupId, opener, onPick, onZoom } = props
  const { id, area } = shape
  const heading = useId()
  return (
    <li aria-labelledby={heading} className="border-b border-b-line px-3 py-1">
      <div className="flex items-center gap-1">
        <h2 id={heading} className="m-0 min-w-0 flex-1 text-[0.875rem] font-semibold">
          Parcel {id}
        </h2>
        <span className="tabular-nums">{hectares(area)}</span>
        <IconButton
          className={iconButton}
          aria-label={`Zoom to parcel ${id}`}
          tooltip="Zoom to the parcel"
          onClick={onZoom}
        >
          <Scan size={16} />
        </IconButton>
        <IconButton
          className={iconButton}
          aria-label={`Remove parcel ${id}`}
          tooltip="Remove the parcel"
          onClick={() => parcels.remove(id)}
        >
          <X size={16} />
        </IconButton>
      </div>
      {(parcels.results[id] ?? []).map((result) => (
        <ResultRow
          key={result.image}
          result={result}
          coloured={coloured}
          classColours={classColours}
          popupId={popupId}
          opener={opener}
          onPick={(picking) => onPick({ ...picking, key: `${id} ${result.image}` })}
          // Without its layer, a new try cannot be sent. With changed fields, it
          // would use other bands than the shown ones.
          canRetry={
            layers.some((layer) => layer.image.id === result.image) &&
            bandsInUse(parcels.bandsOf(result.image)!)
          }
          onRetry={() => parcels.retry(id, result)}
          onToggle={() => parcels.toggle(id, result.image)}
        />
      ))}
    </li>
  )
}

interface ResultProps {
  result: Result
  coloured: boolean
  classColours: ClassColours
  popupId: string
  opener: HTMLElement | undefined
  onPick(picking: Omit<Picking, 'key'>): void
  canRetry: boolean
  onRetry(): void
  onToggle(): void
}

const noNumbers = (ndvi: Ndvi) =>
  ndvi.pixels === 0
    ? 'This parcel is smaller than one pixel.'
    : 'This parcel has no data in this image.'

function ResultRow(props: ResultProps) {
  const { result, coloured, classColours, popupId, opener, onPick } = props
  const { canRetry, onRetry, onToggle } = props
  const { name, value, open } = result
  const named = <span className="min-w-0 flex-1 wrap-anywhere">{name}</span>

  // Without numbers, there is nothing to open: only a text.
  if (typeof value === 'string' || 'message' in value || value.valid === 0) {
    let text
    if (value === 'loading') text = <p className="m-0 text-muted">Loading…</p>
    else if (value === 'outside') text = <p className="m-0 text-muted">Outside this image</p>
    else if ('message' in value) {
      text = (
        <>
          <p className="message m-0" role="alert">
            {value.message}
          </p>
          {value.retry && canRetry && (
            <button type="button" className="mt-1" onClick={onRetry}>
              Try again
            </button>
          )}
        </>
      )
    } else text = <p className="m-0 text-muted">{noNumbers(value)}</p>
    return (
      <div className="py-1">
        <div className="flex">{named}</div>
        {text}
      </div>
    )
  }

  const { valid, pixels, classes, picture } = value
  // Down, so that 99.6% is not said as 100%.
  const data = `${Math.floor((valid * 100) / pixels)}%`
  const number = (of: number | null) => of!.toFixed(2)
  return (
    <div className="py-1">
      <button
        type="button"
        className="flex w-full flex-wrap items-center gap-x-2 border-0 bg-transparent px-0 text-left font-normal"
        aria-expanded={open}
        onClick={onToggle}
      >
        {open ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
        {named}
        <span className="font-semibold tabular-nums">{number(value.mean)}</span>
        <span className="w-full pl-6 text-muted">{classOf(value.mean!)}</span>
      </button>
      {open && (
        <div className="pl-6 tabular-nums">
          <p className="m-0 flex flex-wrap gap-x-3">
            <span>Low {number(value.min)}</span>
            <span>High {number(value.max)}</span>
            <span>SD {number(value.stddev)}</span>
          </p>
          <p className="m-0">Pixels with data: {data}</p>
          <ul className="m-0 list-none p-0 text-muted">
            {CLASSES.map((label, i) => (
              <li
                key={label}
                className={`relative flex items-center gap-2 ${picture ? 'pointer-coarse:min-h-11' : ''}`}
              >
                {/* The colour on the map. Without a picture, there is none. */}
                {picture && <Swatch color={classColours[i] ?? picture.colors[i]} />}
                {`${label} ${share(classes[i] / valid)}`}
                {/* Over the line, so that a screen reader still reads the text. */}
                {picture && (
                  <CategoryButton
                    label={`Change the colour of ${label}`}
                    popupId={popupId}
                    opener={opener}
                    onPress={(button) =>
                      onPick({ index: i, standard: picture.colors[i], opener: button })
                    }
                  />
                )}
              </li>
            ))}
          </ul>
        </div>
      )}
      {valid / pixels < 0.8 && (
        <p className="m-0 pl-6 text-warning">Only {data} of this parcel has data.</p>
      )}
      {coloured && !picture && (
        <p className="m-0 pl-6 text-muted">This parcel cannot be coloured.</p>
      )}
    </div>
  )
}

interface CategoryProps {
  label: string
  popupId: string
  opener: HTMLElement | undefined
  onPress(button: HTMLElement): void
}

function CategoryButton({ label, popupId, opener, onPress }: CategoryProps) {
  const [button, setButton] = useState<HTMLButtonElement | null>(null)
  return (
    <button
      ref={setButton}
      type="button"
      className="absolute inset-0 min-h-0 border-0 bg-transparent p-0 hover:bg-ink/10 pointer-coarse:min-h-0"
      aria-label={label}
      aria-haspopup="dialog"
      // Only on the button of the open popup: the browser then does not close it
      // for a press outside of it, so that onClick does.
      popoverTarget={button && button === opener ? popupId : undefined}
      onClick={(event) => {
        // The browser must not act on popoverTarget: it is already set when this
        // press opens the popup, and would close it at once.
        event.preventDefault()
        onPress(event.currentTarget)
      }}
    />
  )
}
