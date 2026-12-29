import type { Basemap } from './mapSetup.ts'

const KEY = 'basemap'

// The basemap that was shown last in this browser. A browser can refuse to
// store anything: then each map starts with raster.
export function loadBasemapChoice(): Basemap {
  try {
    return localStorage.getItem(KEY) === 'vector' ? 'vector' : 'raster'
  } catch {
    return 'raster'
  }
}

export function saveBasemapChoice(kind: Basemap): void {
  try {
    localStorage.setItem(KEY, kind)
  } catch {
    // Only the next map does not know it.
  }
}
