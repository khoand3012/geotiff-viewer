import type { ImageRecord, NotPlacedReason, Placed, Placement } from './api.ts'
import { bandCount } from './bandCount.ts'

// Why an image has no real position, or is not on the map at all.
export const BADGES: Record<NotPlacedReason, string> = {
  no_crs: 'No CRS detected',
  no_position: 'No position in the file',
  local_crs: 'Local coordinate system',
  not_convertible: 'CRS not supported',
  outside_map: 'Outside the map area',
  crosses_180: 'Crosses the 180° line',
}

// "4 bands (blue, unnamed, red, nir)". A file without names gives an empty list.
export function bandText({ band_count, band_names }: ImageRecord): string {
  const count = bandCount(band_count)
  if (band_names.length === 0) return count
  return `${count} (${band_names.map((name) => name || 'unnamed').join(', ')})`
}

// The texts of a list of images: the list page and the tab Images.
export const NO_IMAGES_TEXT = 'No images yet. Upload a GeoTIFF to start.'
export const LOAD_FAILED_TEXT = 'The images could not be loaded. Is the server running?'
export const REMOVE_FAILED_TEXT = 'The image could not be removed. Please try again.'
export const downloadFailedText = (name: string) =>
  `${name} could not be downloaded. Please try again.`
export const deleteFailedText = (name: string) => `${name} could not be removed. Please try again.`

// What is said about a position: the badge of its reason, and the notes of a
// placed image. The header and "Properties" show them.
export function positionNotes(placement: Placement): { badge: string | null; notes: string[] } {
  const notes = []
  if (placement.placed && placement.source === 'control_points') {
    notes.push('Position from control points')
  }
  if (placement.placed && placement.approximate) notes.push('Approximate position')
  return { badge: placement.reason ? BADGES[placement.reason] : null, notes }
}

// The CRS of the placement comes first: the record can have none.
export function crsText(image: ImageRecord, placed: Placed | null): string {
  return placed?.crs ?? image.crs ?? 'No CRS'
}

export function pixelSizeText({ pixel_size }: ImageRecord): string {
  return pixel_size ? `${pixel_size[0]} × ${pixel_size[1]} (CRS units)` : 'Not known'
}
