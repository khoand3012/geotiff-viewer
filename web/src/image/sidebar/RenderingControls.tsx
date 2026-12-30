import { LIMITS, type Rendering } from './rendering.ts'
import Slider from './Slider.tsx'

interface Props {
  rendering: Rendering
  onRendering(rendering: Rendering): void
}

const SLIDERS: [keyof Rendering, string, ((value: number) => string)?][] = [
  ['opacity', 'Opacity', (value) => `${value}%`],
  ['brightness', 'Brightness'],
  ['contrast', 'Contrast'],
  ['gamma', 'Gamma', (value) => value.toFixed(1)],
  ['saturation', 'Saturation'],
]

// The sliders of the section "Layer rendering".
export default function RenderingControls({ rendering, onRendering }: Props) {
  return SLIDERS.map(([key, label, text]) => (
    <Slider
      key={key}
      label={label}
      {...LIMITS[key]}
      value={rendering[key]}
      text={text?.(rendering[key])}
      onValue={(value) => onRendering({ ...rendering, [key]: value })}
    />
  ))
}
