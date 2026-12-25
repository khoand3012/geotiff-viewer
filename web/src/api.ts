import type { Area } from './view.ts'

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

export const MAX_FILE_BYTES = 500_000_000 // same value as the server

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

export async function uploadImage(file: File): Promise<ImageRecord> {
  const form = new FormData()
  form.append('file', file)
  return (await send('/api/images', { method: 'POST', body: form })).json()
}

export async function deleteImage(id: string): Promise<void> {
  await send(`/api/images/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
