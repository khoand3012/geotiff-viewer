import { useEffect, useState } from 'react'
import { ApiError, getImage, type ImageRecord } from '../shared/api.ts'
import { useImages } from '../shared/useImages.ts'
import ImageView from './ImageView.tsx'

// One image at its own address. The list shows the same view in a dialog.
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

  // For the sidebar. After the effect above, so that the image is asked first.
  const images = useImages()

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
    // With `image-page`, styles.css keeps no room for a scroll bar.
    <main className="image-page h-dvh max-w-none p-0">
      <ImageView image={image} images={images} />
    </main>
  )
}
