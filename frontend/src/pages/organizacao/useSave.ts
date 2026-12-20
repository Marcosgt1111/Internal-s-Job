import { useState } from 'react'
import { useRevalidator } from 'react-router'
import { ApiError, messageOf } from '../../lib/api'
import { fieldOf, type OrganizationField } from '../../lib/organization'

type Errors = Partial<Record<OrganizationField, string>>

/** O que toda janela de cadastro recebe da tela. */
export type DialogProps = {
  /** Fecha a janela, recarrega os dados e mostra o aviso. */
  onSaved: (notice: string) => void
  /** Busca os dados atuais. Se o item mudou, a janela reabre com eles. */
  onReload: () => void
  onClose: () => void
}

/** Envio de uma janela de cadastro: espera, erro geral e erros por campo. */
export function useSave() {
  const { revalidate } = useRevalidator()
  const [pending, setPending] = useState(false)
  const [errors, setErrors] = useState<Errors>({})
  const [error, setError] = useState('')
  /** Outra pessoa mudou ou excluiu o item. */
  const [isStale, setIsStale] = useState(false)

  /** Mostra os erros encontrados antes do envio. Devolve se não há nenhum. */
  function check(found: Errors): boolean {
    setError('')
    setErrors(found)
    return Object.keys(found).length === 0
  }

  /** Chama a API e devolve se deu certo. */
  async function save(send: () => Promise<unknown>): Promise<boolean> {
    if (pending) return false
    setError('')
    setErrors({})
    setIsStale(false)
    setPending(true)
    try {
      await send()
      return true
    } catch (cause) {
      const code = cause instanceof ApiError ? cause.code : ''
      const field = fieldOf(code)
      if (field) setErrors({ [field]: messageOf(cause) })
      else setError(messageOf(cause))
      setIsStale(code === 'stale' || code === 'not_found')
      if (cause instanceof ApiError && cause.status === 401) void revalidate()
      return false
    } finally {
      setPending(false)
    }
  }

  return { pending, errors, error, isStale, check, save }
}
