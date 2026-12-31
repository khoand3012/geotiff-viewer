// The colours that the user chose for the land classes of the parcels. They are
// kept in this browser, as the basemap is.

// By the number of the class. Only the colours that differ from the standard.
export type ClassColours = Partial<Record<number, string>>

const KEY = 'classColours'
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
