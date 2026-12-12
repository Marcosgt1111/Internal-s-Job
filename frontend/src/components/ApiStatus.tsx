import { useEffect, useState } from 'react'
import { healthMessage, toHealthState, type HealthState } from '../health'
import { Note } from './Note'

const tones = { checking: 'info', ok: 'ok', error: 'bad' } as const

/** Mostra se a API e o banco respondem. A resposta fica só na memória da tela. */
export function ApiStatus() {
  const [state, setState] = useState<HealthState>('checking')

  useEffect(() => {
    const controller = new AbortController()

    fetch('/api/health', { signal: controller.signal, cache: 'no-store' })
      .then((response) => response.json())
      .then((body) => setState(toHealthState(body)))
      .catch(() => {
        if (!controller.signal.aborted) setState(toHealthState(null))
      })

    return () => controller.abort()
  }, [])

  return <Note tone={tones[state]}>{healthMessage(state)}</Note>
}
