import { cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { filterOf, firstRendering, type Rendering } from './rendering.ts'
import RenderingFilters from './RenderingFilters.tsx'

afterEach(cleanup)

const changed: Rendering = {
  opacity: 100,
  brightness: 10,
  contrast: 20,
  gamma: 1.5,
  saturation: 50,
}

describe('RenderingFilters', () => {
  it('has one filter for equal values, and none for the start values', () => {
    const { container } = render(
      <RenderingFilters renderings={[changed, firstRendering, { ...changed, opacity: 40 }]} />,
    )
    const filters = container.querySelectorAll('filter')
    const { id, slope, intercept, exponent, matrix } = filterOf(changed)!

    expect(filters).toHaveLength(1)
    expect(filters[0].id).toBe(id)
    expect(filters[0].getAttribute('color-interpolation-filters')).toBe('sRGB')
    const [linear, gamma, colour] = filters[0].children
    expect(filters[0].children).toHaveLength(3)
    expect([linear.tagName, gamma.tagName, colour.tagName]).toEqual([
      'feComponentTransfer',
      'feComponentTransfer',
      'feColorMatrix',
    ])
    // Red, green and blue only: the alpha stays.
    const attributes = (step: Element, names: string[]) =>
      [...step.children].map((func) => [
        func.tagName,
        ...names.map((name) => func.getAttribute(name)),
      ])
    expect(attributes(linear, ['type', 'slope', 'intercept'])).toEqual(
      ['feFuncR', 'feFuncG', 'feFuncB'].map((name) => [
        name,
        'linear',
        String(slope),
        String(intercept),
      ]),
    )
    expect(attributes(gamma, ['type', 'exponent'])).toEqual(
      ['feFuncR', 'feFuncG', 'feFuncB'].map((name) => [name, 'gamma', String(exponent)]),
    )
    expect(colour.getAttribute('type')).toBe('matrix')
    expect(colour.getAttribute('values')).toBe(matrix.join(' '))
  })

  // Some browsers ignore a filter of an SVG with "display: none".
  it('takes no room, and is hidden only from screen readers', () => {
    const { container } = render(<RenderingFilters renderings={[changed]} />)
    const svg = container.querySelector('svg')!
    expect(svg.getAttribute('aria-hidden')).toBe('true')
    expect(svg.getAttribute('width')).toBe('0')
    expect(svg.getAttribute('height')).toBe('0')
    expect(svg.getAttribute('class')).toBe('absolute')
    expect(svg.getAttribute('style')).toBeNull()
  })
})
