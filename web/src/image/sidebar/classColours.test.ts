import { afterEach, describe, expect, it, vi } from 'vitest'
import { loadClassColours, saveClassColours, withColour } from './classColours.ts'

const standard = ['#2563eb', '#d6a15c', '#c7e34b', '#15803d']

afterEach(() => {
  localStorage.clear()
  vi.restoreAllMocks()
})

describe('the chosen colours', () => {
  it('holds only the colours that differ from the standard', () => {
    const red = withColour({}, 0, '#ff0000', standard[0])
    expect(red).toEqual({ 0: '#ff0000' })
    const both = withColour(red, 3, '#000000', standard[3])
    expect(both).toEqual({ 0: '#ff0000', 3: '#000000' })
    expect(withColour(both, 0, standard[0], standard[0])).toEqual({ 3: '#000000' })
  })

  it('are kept in the browser', () => {
    expect(loadClassColours()).toEqual({})
    saveClassColours({ 1: '#00ff00', 3: '#000000' })
    expect(loadClassColours()).toEqual({ 1: '#00ff00', 3: '#000000' })
  })

  it.each([
    ['not JSON', '{'],
    ['null', 'null'],
    ['a number', '7'],
    ['a text', '"#ff0000"'],
  ])('ignores a stored value that is %s', (_, stored) => {
    localStorage.setItem('classColours', stored)
    expect(loadClassColours()).toEqual({})
  })

  it('ignores the entries that are not valid', () => {
    const stored = { 0: '#FF0000', 1: 'red', 2: '#fff', 3: 5, 4: '#000000', x: '#000000' }
    localStorage.setItem('classColours', JSON.stringify(stored))
    expect(loadClassColours()).toEqual({ 0: '#ff0000' })
  })

  it('does without a browser that refuses to store them', () => {
    const refuse = () => {
      throw new DOMException('refused', 'SecurityError')
    }
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(refuse)
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(refuse)
    expect(loadClassColours()).toEqual({})
    expect(() => saveClassColours({ 0: '#ff0000' })).not.toThrow()
  })
})
