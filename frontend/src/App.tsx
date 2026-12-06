import { useEffect, useState } from 'react'
import { healthMessage, toHealthState, type HealthState } from './health'

function App() {
  const [state, setState] = useState<HealthState>('checking')

  useEffect(() => {
    const controller = new AbortController()

    fetch('/api/health', { signal: controller.signal })
      .then((response) => response.json())
      .then((body) => setState(toHealthState(body)))
      .catch((error: unknown) => {
        if (!controller.signal.aborted) {
          console.error(error)
          setState(toHealthState(null))
        }
      })

    return () => controller.abort()
  }, [])

  return (
    <main className="status">
      <h1>Internal's Job Site</h1>
      <p role="status" data-state={state}>
        {healthMessage(state)}
      </p>
    </main>
  )
}

export default App
