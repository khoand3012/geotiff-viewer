import { useEffect, useState } from 'react'
import { ApiError, getImage, type ImageRecord } from './api.ts'
import { bandCount } from './bandCount.ts'

// "4 bands (blue, unnamed, red, nir)". A file without names gives an empty list.
function bandText({ band_count, band_names }: ImageRecord): string {
  const count = bandCount(band_count)
  if (band_names.length === 0) return count
  return `${count} (${band_names.map((name) => name || 'unnamed').join(', ')})`
}

export default function ImagePage({ id }: { id: string }) {
  const [image, setImage] = useState<ImageRecord | null>(null)
  const [failure, setFailure] = useState<'not found' | 'not loaded' | null>(null)

  useEffect(() => {
    getImage(id).then(
      (record) => {
        setImage(record)
        document.title = record.original_name
      },
      (error) =>
        setFailure(error instanceof ApiError && error.status === 404 ? 'not found' : 'not loaded'),
    )
  }, [id])

  if (failure === 'not found') {
    return (
      <main>
        <h1>Image not found</h1>
      </main>
    )
  }
  if (failure === 'not loaded') {
    return (
      <main>
        <p className="message" role="alert">
          The image could not be loaded. Is the server running?
        </p>
      </main>
    )
  }
  if (!image) {
    return (
      <main>
        <p>Loading…</p>
      </main>
    )
  }

  return (
    <main className="image-page">
      <h1>{image.original_name}</h1>
      <dl>
        <dt>Size</dt>
        <dd>
          {image.width} × {image.height} pixels
        </dd>
        <dt>Bands</dt>
        <dd>{bandText(image)}</dd>
        <dt>Data type</dt>
        <dd>{image.data_type}</dd>
        <dt>CRS</dt>
        <dd>{image.crs ?? 'No CRS'}</dd>
        <dt>Pixel size</dt>
        <dd>
          {image.pixel_size
            ? `${image.pixel_size[0]} × ${image.pixel_size[1]} (CRS units)`
            : 'Not known'}
        </dd>
      </dl>
      {image.bands_assumed && <p>Band order assumed</p>}
      <div className="picture">
        <img src={`/api/images/${image.id}/preview`} alt={image.original_name} />
      </div>
    </main>
  )
}
