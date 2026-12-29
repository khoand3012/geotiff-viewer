export interface Area {
  x: number
  y: number
  width: number
  height: number
}

export interface ImageRecord {
  id: string
  original_name: string
  uploaded_at: string
  file_size: number
  width: number
  height: number
  band_count: number
  band_names: string[]
  data_type: string
  nodata: string | null
  crs: string | null
  pixel_size: [number, number] | null
  bands_assumed: boolean
}

// Why the position of an image is not real.
export type UnreferencedReason = 'no_crs' | 'local_crs' | 'no_position'

export type NotPlacedReason =
  | UnreferencedReason
  | 'not_convertible'
  | 'outside_map'
  | 'crosses_180'

export interface Placed {
  placed: true
  crs: string | null
  reason?: UnreferencedReason // placed although it has no real position
  source: 'geotransform' | 'control_points'
  approximate: boolean
  extent: [number, number, number, number] // west, south, east, north, EPSG:3857
  min_zoom: number
  max_zoom: number
  tiles: string // address with {z}, {x} and {y}
}

export type Placement = Placed | { placed: false; reason: NotPlacedReason }

// The numbers of one band, without NoData and masked pixels.
export interface BandNumbers {
  min: number
  max: number
  mean: number
  stddev: number
  low: number // 2nd percentile
  high: number // 98th percentile
  codes: number[] | null // null: other values than a few whole numbers
}

export interface Legend {
  kind: 'ramp' | 'classes' | 'codes'
  entries: { value: number | null; color: string }[]
}

// What to draw for a display.
export interface DisplayAnswer {
  tiles: string // address with {z}, {x} and {y}
  legend: Legend | null
}

export interface Config {
  basemap_url: string
  basemap_attribution: string
  basemap_vector_url: string // a style; empty: no vector basemap
  max_file_bytes: number // the largest file of an upload
}

// An answer of the server with an error status. The message is the server's
// own text, or empty when the answer has none.
export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

// All addresses are relative, so that the app works from another computer.
async function send(url: string, init?: RequestInit): Promise<Response> {
  const response = await fetch(url, init)
  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string } | null
    throw new ApiError(response.status, body?.error ?? '')
  }
  return response
}

export async function listImages(): Promise<ImageRecord[]> {
  return (await send('/api/images')).json()
}

export async function getImage(id: string): Promise<ImageRecord> {
  return (await send(`/api/images/${encodeURIComponent(id)}`)).json()
}

// A sharp WebP picture of one area, given in pixels of the original image.
export async function getRegion(
  id: string,
  { x, y, width, height }: Area,
  signal: AbortSignal,
): Promise<Blob> {
  const query = `x=${x}&y=${y}&width=${width}&height=${height}`
  return (await send(`/api/images/${encodeURIComponent(id)}/region?${query}`, { signal })).blob()
}

// The place of one image on the world map, or why it has none.
export async function getPlacement(id: string, signal: AbortSignal): Promise<Placement> {
  return (await send(`/api/images/${encodeURIComponent(id)}/map`, { signal })).json()
}

export async function getBand(id: string, band: number, signal: AbortSignal): Promise<BandNumbers> {
  return (await send(`/api/images/${encodeURIComponent(id)}/bands/${band}`, { signal })).json()
}

// Makes the files of a display. The query has its settings.
export async function getDisplay(
  id: string,
  query: string,
  signal: AbortSignal,
): Promise<DisplayAnswer> {
  return (await send(`/api/images/${encodeURIComponent(id)}/display?${query}`, { signal })).json()
}

export async function getConfig(signal: AbortSignal): Promise<Config> {
  return (await send('/api/config', { signal })).json()
}

// Uses XMLHttpRequest, because fetch does not report how much is sent.
// onProgress gets the sent part, from 0 to 1. After 1, the server still has to
// make the pictures.
export function uploadImage(file: File, onProgress: (sent: number) => void): Promise<ImageRecord> {
  const form = new FormData()
  form.append('file', file)
  return new Promise((resolve, reject) => {
    const request = new XMLHttpRequest()
    request.upload.addEventListener('progress', ({ lengthComputable, loaded, total }) => {
      if (lengthComputable) onProgress(loaded / total)
    })
    request.addEventListener('load', () => {
      let body: unknown = null
      try {
        body = JSON.parse(request.responseText)
      } catch {
        // Not an answer of the server itself. The error below has no message.
      }
      if (request.status === 201 && body) resolve(body as ImageRecord)
      else reject(new ApiError(request.status, (body as { error?: string } | null)?.error ?? ''))
    })
    for (const failure of ['error', 'abort']) {
      request.addEventListener(failure, () => reject(new TypeError('The upload failed')))
    }
    request.open('POST', '/api/images')
    request.send(form)
  })
}

export async function deleteImage(id: string): Promise<void> {
  await send(`/api/images/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
