import ListPage from './ListPage.tsx'

export default function App() {
  return window.location.pathname === '/' ? <ListPage /> : null
}
