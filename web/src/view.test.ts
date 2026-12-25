import { describe, expect, it } from 'vitest'
import {
  fitView,
  MAX_SCALE,
  moveBy,
  needsSharp,
  visibleArea,
  zoomAt,
  type Size,
  type View,
} from './view.ts'

const image: Size = { width: 4000, height: 2000 }
const frame: Size = { width: 1000, height: 1000 }

describe('fitView', () => {
  it('makes a large image smaller and puts it in the middle', () => {
    expect(fitView(image, frame)).toEqual({ scale: 0.25, x: 0, y: 250 })
  })

  it('keeps the size of a small image', () => {
    expect(fitView({ width: 100, height: 50 }, frame)).toEqual({ scale: 1, x: 450, y: 475 })
  })
})

describe('zoomAt', () => {
  const large: View = { scale: 1, x: -1000, y: -500 }

  it('keeps the image point under the pointer in place', () => {
    // The point under (300, 400) is (1300, 900) of the image.
    expect(zoomAt(large, 2, 300, 400, image, frame)).toEqual({ scale: 2, x: -2300, y: -1400 })
  })

  it('stops at the largest scale', () => {
    expect(zoomAt(large, 1000, 0, 0, image, frame).scale).toBe(MAX_SCALE)
  })

  it('stops at the fit scale, and then equals fitView', () => {
    expect(zoomAt(large, 0.001, 900, 100, image, frame)).toEqual(fitView(image, frame))
  })

  it('equals fitView again after the same steps in and out', () => {
    let view = fitView(image, frame)
    for (let i = 0; i < 3; i++) view = zoomAt(view, 1.5, 500, 500, image, frame)
    for (let i = 0; i < 3; i++) view = zoomAt(view, 1 / 1.5, 500, 500, image, frame)
    expect(view).toEqual(fitView(image, frame))
  })
})

describe('moveBy', () => {
  const large: View = { scale: 1, x: -1000, y: -500 }

  it('moves the picture', () => {
    expect(moveBy(large, 30, -40, image, frame)).toEqual({ scale: 1, x: -970, y: -540 })
  })

  it('leaves no empty space at the edges of a larger picture', () => {
    expect(moveBy(large, 9999, 9999, image, frame)).toEqual({ scale: 1, x: 0, y: 0 })
    expect(moveBy(large, -9999, -9999, image, frame)).toEqual({ scale: 1, x: -3000, y: -1000 })
  })

  it('keeps a smaller side in the middle', () => {
    // 2000 x 1000 in a frame of 1000 x 1500: only the height is smaller.
    const view = moveBy({ scale: 0.5, x: -100, y: 0 }, 0, 700, image, { width: 1000, height: 1500 })
    expect(view).toEqual({ scale: 0.5, x: -100, y: 250 })
  })
})

describe('visibleArea', () => {
  it('is the whole image at the fit scale', () => {
    expect(visibleArea(fitView(image, frame), image, frame)).toEqual({
      x: 0,
      y: 0,
      width: 4000,
      height: 2000,
    })
  })

  it('covers partly visible pixels with whole numbers', () => {
    const area = visibleArea({ scale: 1, x: -1000.5, y: -500 }, image, frame)
    expect(area).toEqual({ x: 1000, y: 500, width: 1001, height: 1000 })
  })

  it('stays inside the image and is at least 1 x 1', () => {
    const tiny = { width: 4, height: 4 }
    expect(visibleArea({ scale: 8, x: -31996, y: -15996 }, image, tiny)).toEqual({
      x: 3999,
      y: 1999,
      width: 1,
      height: 1,
    })
    expect(visibleArea({ scale: 8, x: -40000, y: -20000 }, image, tiny)).toEqual({
      x: 3999,
      y: 1999,
      width: 1,
      height: 1,
    })
  })
})

describe('needsSharp', () => {
  const at = (scale: number): View => ({ scale, x: 0, y: 0 })

  it('is never true for an image of 2048 pixels or less', () => {
    const small = { width: 2048, height: 100 }
    for (const scale of [0.1, 1, MAX_SCALE]) {
      expect(needsSharp(at(scale), small, 3)).toBe(false)
    }
  })

  it('is true when the preview has too few pixels for the screen', () => {
    const large = { width: 10980, height: 10980 }
    const fit = fitView(large, { width: 700, height: 700 })
    expect(needsSharp(fit, large, 1)).toBe(false)
    expect(needsSharp(at(1), large, 1)).toBe(true)
    // A screen with 3 device pixels in one CSS pixel needs more detail.
    expect(needsSharp(fit, large, 3)).toBe(true)
  })
})
