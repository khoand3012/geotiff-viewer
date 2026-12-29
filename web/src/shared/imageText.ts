import type { ImageRecord, NotPlacedReason } from './api.ts'
import { bandCount } from './bandCount.ts'

// Why an image is not on the map.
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
