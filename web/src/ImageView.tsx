import type { ReactNode } from 'react'
import type { ImageRecord } from './api.ts'
import { bandCount } from './bandCount.ts'
import PictureViewer from './PictureViewer.tsx'

// "4 bands (blue, unnamed, red, nir)". A file without names gives an empty list.
function bandText({ band_count, band_names }: ImageRecord): string {
  const count = bandCount(band_count)
  if (band_names.length === 0) return count
  return `${count} (${band_names.map((name) => name || 'unnamed').join(', ')})`
}

// The details and the picture. The parent gives the height. Children, such as
// a close button, go at the end of the details.
export default function ImageView({ image, children }: { image: ImageRecord; children?: ReactNode }) {
  return (
    <div className="image-view">
      <header className="image-head">
        <div className="image-info">
          <h1>{image.original_name}</h1>
          {image.bands_assumed && <p className="note">Band order assumed</p>}
          <dl>
            <div>
              <dt>Size</dt>
              <dd>
                {image.width} × {image.height} pixels
              </dd>
            </div>
            <div>
              <dt>Bands</dt>
              <dd>{bandText(image)}</dd>
            </div>
            <div>
              <dt>Data type</dt>
              <dd>{image.data_type}</dd>
            </div>
            <div>
              <dt>CRS</dt>
              <dd>{image.crs ?? 'No CRS'}</dd>
            </div>
            <div>
              <dt>Pixel size</dt>
              <dd>
                {image.pixel_size
                  ? `${image.pixel_size[0]} × ${image.pixel_size[1]} (CRS units)`
                  : 'Not known'}
              </dd>
            </div>
          </dl>
        </div>
        {children}
      </header>
      <PictureViewer key={image.id} image={image} />
    </div>
  )
}
