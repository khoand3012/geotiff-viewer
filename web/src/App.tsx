import { lazy, Suspense } from 'react'
import ListPage from './list/ListPage.tsx'
import LoadBoundary from './shared/LoadBoundary.tsx'

// The list is the start page, so its code is in the first file.
const ImagePage = lazy(() => import('./image/ImagePage.tsx'))

// Two pages do not need a router package.
function page() {
  const path = window.location.pathname
  if (path === '/') return <ListPage />

  const id = /^\/images\/([^/]+)$/.exec(path)?.[1]
  if (id) return <ImagePage id={id} />

  return (
    <main>
      <h1>Page not found</h1>
    </main>
  )
}

export default function App() {
  return (
    <LoadBoundary>
      <Suspense
        fallback={
          <main>
            <p>Loading…</p>
          </main>
        }
      >
        {page()}
      </Suspense>
    </LoadBoundary>
  )
}
