interface SliderProps {
  label: string
  value: number
  min: number
  max: number
  step: number
  text?: string // shown in place of the value, for example "100%"
  onValue(value: number): void // with each move
}

// A slider with its number.
export default function Slider({ label, value, min, max, step, text, onValue }: SliderProps) {
  return (
    <label className="flex flex-col">
      <span className="flex justify-between gap-2">
        <span className="text-muted">{label}</span>
        <span className="tabular-nums" data-testid={`${label} value`}>
          {text ?? value}
        </span>
      </span>
      <input
        type="range"
        className="min-h-8 w-full cursor-pointer accent-accent pointer-coarse:min-h-11"
        aria-label={label}
        min={min}
        max={max}
        step={step}
        value={value}
        onChange={(event) => onValue(Number(event.target.value))}
      />
    </label>
  )
}
