import { describe, expect, it } from 'vitest'
import {
  filterOf,
  filterStyle,
  firstRendering,
  LIMITS,
  sameRendering,
  type Rendering,
} from './rendering.ts'

const changed: Rendering = {
  opacity: 100,
  brightness: 10,
  contrast: 20,
  gamma: 1.5,
  saturation: 50,
}
const filter = (more: Partial<Rendering>) => filterOf({ ...firstRendering, ...more })!

function expectRow(matrix: number[], row: number, numbers: number[]) {
  const got = matrix.slice(row * 5, row * 5 + 5)
  expect(got).toHaveLength(numbers.length)
  numbers.forEach((number, i) => expect(got[i]).toBeCloseTo(number, 4))
}

describe('the values', () => {
  it('start with no change, inside the limits of the design', () => {
    expect(firstRendering).toEqual({
      opacity: 100,
      brightness: 0,
      contrast: 0,
      gamma: 1,
      saturation: 0,
    })
    expect(LIMITS).toEqual({
      opacity: { min: 0, max: 100, step: 1 },
      brightness: { min: -100, max: 100, step: 1 },
      contrast: { min: -100, max: 100, step: 1 },
      gamma: { min: 0.1, max: 3, step: 0.1 },
      saturation: { min: -100, max: 100, step: 1 },
    })
  })

  it('are the same only when all five are', () => {
    expect(sameRendering(changed, { ...changed })).toBe(true)
    for (const key of Object.keys(changed) as (keyof Rendering)[]) {
      expect(sameRendering(changed, { ...changed, [key]: 0.5 })).toBe(false)
    }
  })
})

describe('filterOf', () => {
  it('is null at the start values, also with another opacity', () => {
    expect(filterOf(firstRendering)).toBeNull()
    expect(filterOf({ ...firstRendering, opacity: 40 })).toBeNull()
    expect(filterStyle({ ...firstRendering, opacity: 40 })).toBeUndefined()
  })

  it.each([
    ['brightness', 10],
    ['contrast', 20],
    ['gamma', 1.5],
    ['saturation', 50],
  ] as const)('is a filter for %s alone', (key, value) => {
    expect(filterOf({ ...firstRendering, [key]: value })).not.toBeNull()
  })

  it('has the numbers of the design', () => {
    const { slope, intercept, exponent, matrix } = filterOf(changed)!
    expect(slope).toBeCloseTo(1.44, 4)
    expect(intercept).toBeCloseTo(-0.12, 4)
    expect(exponent).toBeCloseTo(0.6667, 4)
    expect(matrix).toHaveLength(20)
    expectRow(matrix, 0, [1.3937, -0.3576, -0.0361, 0, 0])
    expectRow(matrix, 1, [-0.1063, 1.1424, -0.0361, 0, 0])
    expectRow(matrix, 2, [-0.1063, -0.3576, 1.4639, 0, 0])
    expectRow(matrix, 3, [0, 0, 0, 1, 0])
  })

  it('makes all colours grey at the lowest contrast and saturation', () => {
    expect(filter({ contrast: -100 })).toMatchObject({ slope: 0, intercept: 0.5 })
    const { matrix } = filter({ saturation: -100 })
    for (const row of [0, 1, 2]) expectRow(matrix, row, [0.2126, 0.7152, 0.0722, 0, 0])
  })

  it('has an id from the four values, without the opacity', () => {
    expect(filterOf(changed)!.id).toBe('rendering-b10-c20-g1.5-s50')
    expect(filterOf({ ...changed, opacity: 40 })!.id).toBe(filterOf({ ...changed })!.id)
    const ids = (['brightness', 'contrast', 'gamma', 'saturation'] as const).map(
      (key) => filterOf({ ...changed, [key]: 2 })!.id,
    )
    expect(new Set([...ids, filterOf(changed)!.id]).size).toBe(5)
    expect(filterStyle(changed)).toBe('url("#rendering-b10-c20-g1.5-s50")')
  })
})
