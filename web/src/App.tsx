import ImagePage from './ImagePage.tsx'
import ListPage from './ListPage.tsx'

// Two pages do not need a router package.
export default function App() {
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
