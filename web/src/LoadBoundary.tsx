import { Component, type ReactNode } from 'react'

// Some code loads only when it is needed. That fails when the server has
// stopped, or has a newer build than this open page.
export default class LoadBoundary extends Component<{ children: ReactNode }> {
  state = { failed: false }

  static getDerivedStateFromError() {
    return { failed: true }
  }

  render() {
    if (!this.state.failed) return this.props.children
    return (
      <main>
        <p className="message" role="alert">
          The page could not be shown. Check that the server is running. Reload the page to try again.
        </p>
      </main>
    )
  }
}
