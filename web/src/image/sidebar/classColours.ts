// The colours that the user chose for the land classes of the parcels. They are
// kept in this browser, as the basemap is.

import { useCallback, useEffect, useRef, useState } from 'react'

// By the number of the class. Only the colours that differ from the standard.
export type ClassColours = Partial<Record<number, string>>

const KEY = 'classColours'
const SAVE_AFTER = 300 // ms without a change
const CLASSES = 4
const CODE = /^#[0-9a-f]{6}$/i

// What is not valid is left out. A browser can refuse to store anything.
export function loadClassColours(): ClassColours {
  const colours: ClassColours = {}
  try {
    const stored = JSON.parse(localStorage.getItem(KEY) ?? '{}') as ClassColours | null
    for (let i = 0; i < CLASSES; i++) {
      const colour = stored?.[i]
      if (typeof colour === 'string' && CODE.test(colour)) colours[i] = colour.toLowerCase()
    }
  } catch {
    // The standard colours.
  }
  return colours
}

export function saveClassColours(colours: ClassColours): void {
  try {
    localStorage.setItem(KEY, JSON.stringify(colours))
  } catch {
    // They last until the viewer closes.
  }
}

export function withColour(
  colours: ClassColours,
  index: number,
  colour: string,
  standard: string,
): ClassColours {
  const next = { ...colours }
  if (colour === standard) delete next[index]
  else next[index] = colour
  return next
}

// The chosen colours of one viewer. A drag over the wheel changes them many
// times a second, so they are stored when the changes stop, and at once when the
// viewer closes or the page is left.
export function useClassColours(): [ClassColours, (colours: ClassColours) => void] {
  const [colours, setColours] = useState(loadClassColours)
  const unsaved = useRef<ClassColours | null>(null)

  const save = useCallback(() => {
    if (unsaved.current) saveClassColours(unsaved.current)
    unsaved.current = null
  }, [])

  useEffect(() => {
    const timer = setTimeout(save, SAVE_AFTER)
    return () => clearTimeout(timer)
  }, [colours, save])

  useEffect(() => {
    window.addEventListener('pagehide', save)
    return () => {
      window.removeEventListener('pagehide', save)
      save()
    }
  }, [save])

  const change = useCallback((next: ClassColours) => {
    unsaved.current = next
    setColours(next)
  }, [])

  return [colours, change]
}
