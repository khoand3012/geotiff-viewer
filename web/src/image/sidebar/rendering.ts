// How a finished layer looks: its opacity, and the filter of the browser that
// changes its colours. No React.
export interface Rendering {
  opacity: number // 0 to 100
  brightness: number // -100 to 100
  contrast: number // -100 to 100
  gamma: number // 0.1 to 3
  saturation: number // -100 to 100
}

export const firstRendering: Rendering = {
  opacity: 100,
  brightness: 0,
  contrast: 0,
  gamma: 1,
  saturation: 0,
}

export const LIMITS: Record<keyof Rendering, { min: number; max: number; step: number }> = {
  opacity: { min: 0, max: 100, step: 1 },
  brightness: { min: -100, max: 100, step: 1 },
  contrast: { min: -100, max: 100, step: 1 },
  gamma: { min: 0.1, max: 3, step: 0.1 },
  saturation: { min: -100, max: 100, step: 1 },
}

export interface Filter {
  id: string // from the four values, so that equal values share one filter
  slope: number
  intercept: number
  exponent: number
  matrix: number[] // 20 numbers, for feColorMatrix
}

// The part of each colour in the grey of a pixel.
const GREY = [0.2126, 0.7152, 0.0722]

// null at the start values: a layer then has no filter, and the pixels of today.
export function filterOf({ brightness, contrast, gamma, saturation }: Rendering): Filter | null {
  if (
    brightness === firstRendering.brightness &&
    contrast === firstRendering.contrast &&
    gamma === firstRendering.gamma &&
    saturation === firstRendering.saturation
  ) {
    return null
  }
  const slope = (1 + contrast / 100) ** 2
  const s = 1 + saturation / 100
  // Each colour: grey + (v - grey) * s. The alpha stays.
  const colours = [0, 1, 2].flatMap((row) => [
    ...GREY.map((part, column) => part * (1 - s) + (row === column ? s : 0)),
    0,
    0,
  ])
  return {
    id: `rendering-b${brightness}-c${contrast}-g${gamma}-s${saturation}`,
    slope,
    // Contrast turns around middle grey.
    intercept: 0.5 - 0.5 * slope + brightness / 100,
    exponent: 1 / gamma,
    matrix: [...colours, 0, 0, 0, 1, 0],
  }
}

// The value of the CSS property "filter".
export function filterStyle(rendering: Rendering): string | undefined {
  const filter = filterOf(rendering)
  return filter ? `url("#${filter.id}")` : undefined
}

export function sameRendering(a: Rendering, b: Rendering): boolean {
  return (Object.keys(firstRendering) as (keyof Rendering)[]).every((key) => a[key] === b[key])
}
