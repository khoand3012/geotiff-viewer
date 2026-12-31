import { describe, expect, it } from 'vitest'
import { recolour } from './recolour.ts'

const standard = ['#2563eb', '#d6a15c', '#c7e34b', '#15803d']
// A picture of 5 x 1 pixels, one of each entry, as Go writes a paletted PNG.
// Both were made with zlib of Node, so that its check numbers are not our own.
const picture =
  'iVBORw0KGgoAAAANSUhEUgAAAAUAAAABCAMAAAAhIJTBAAAAD1BMVEUAAAAlY+vWoVzH40sVgD16rehGAAAAAXRSTlMAQObYZgAAAA5JREFUeJxjYGBkYmYBAAAaAAswLpoOAAAAAElFTkSuQmCC'
// The same, with water red, thin plants black and dense plants white.
const recoloured =
  'iVBORw0KGgoAAAANSUhEUgAAAAUAAAABCAMAAAAhIJTBAAAAD1BMVEUAAAD/AADWoVwAAAD///+cJuyYAAAAAXRSTlMAQObYZgAAAA5JREFUeJxjYGBkYmYBAAAaAAswLpoOAAAAAElFTkSuQmCC'

describe('recolour', () => {
  it('replaces the four colours and their check number, and no pixel', () => {
    expect(recolour(picture, ['#ff0000', '#d6a15c', '#000000', '#ffffff'])).toBe(recoloured)
  })

  it('gives the same picture for its own colours', () => {
    expect(recolour(picture, standard)).toBe(picture)
    expect(recolour(recoloured, standard)).toBe(picture)
  })

  const bytes = atob(picture)
  const changed = (at: number, value: string) =>
    btoa(bytes.slice(0, at) + value + bytes.slice(at + value.length))

  it.each([
    ['not base64', '***'],
    ['too short', picture.slice(0, 40)],
    ['another file', changed(1, 'GIF')],
    ['without the table at its place', changed(37, 'IDAT')],
    ['with a table of another size', changed(36, '\x0c')],
  ])('leaves a picture that is %s', (_, other) => {
    expect(recolour(other, ['#ff0000', '#ff0000', '#ff0000', '#ff0000'])).toBe(other)
  })
})
