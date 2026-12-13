import { useCallback, useEffect, useState } from 'react'
import { useRevalidator } from 'react-router'
import { api, ApiError, messageOf } from './api'

type State<T> = { path: string; data?: T; error?: ApiError }

/** Carrega dados da API para a tela. Com a sessão vencida, leva para a Entrada. */
export function useApi<T>(path: string) {
  const { revalidate } = useRevalidator()
  const [attempt, setAttempt] = useState(0)
  const [state, setState] = useState<State<T>>({ path })

  useEffect(() => {
    const controller = new AbortController()
    api<T>(path, { signal: controller.signal })
      .then((data) => setState({ path, data }))
      .catch((cause: unknown) => {
        if (controller.signal.aborted) return
        const error = cause instanceof ApiError ? cause : new ApiError(0, 'unknown', messageOf(cause))
        setState({ path, error })
        if (error.status === 401) void revalidate()
      })
    return () => controller.abort()
  }, [path, attempt, revalidate])

  /** Busca de novo. Os dados atuais continuam na tela até os novos chegarem. */
  const reload = useCallback(() => {
    setState((current) => ({ path: current.path, data: current.data }))
    setAttempt((current) => current + 1)
  }, [])

  // Ao trocar de endereço, os dados do anterior não servem mais.
  const { data, error } = state.path === path ? state : { data: undefined, error: undefined }
  return { data, error, reload }
}
