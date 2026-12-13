import { useState } from 'react'
import { api, messageOf } from '../lib/api'
import { useSession } from '../lib/session'
import { ConfirmDialog } from './ConfirmDialog'
import { Field } from './Field'

type ReloginDialogProps = {
  confirmLabel: string
  /** Chamada com a sessão nova já valendo. */
  onLoggedIn: () => void
  onClose: () => void
}

/**
 * Entrada por cima da tela, para não perder o que foi digitado quando a sessão vence. Pede só a
 * senha: o e-mail é o de quem estava usando, e outra conta não assume o formulário aberto.
 */
export function ReloginDialog({ confirmLabel, onLoggedIn, onClose }: ReloginDialogProps) {
  const { email } = useSession()
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function login() {
    if (pending) return
    setError('')
    setPending(true)
    try {
      await api('/auth/login', { method: 'POST', body: { email, password } })
      onLoggedIn()
    } catch (cause) {
      setError(messageOf(cause))
      setPassword('')
      setPending(false)
    }
  }

  return (
    <ConfirmDialog
      title="Sua sessão terminou"
      confirmLabel={confirmLabel}
      pending={pending}
      error={error}
      onConfirm={() => void login()}
      onClose={onClose}
    >
      <p>
        O que você escreveu continua aqui. Digite a senha de <strong>{email}</strong> para continuar.
      </p>
      <form
        onSubmit={(event) => {
          event.preventDefault()
          void login()
        }}
      >
        <Field label="Senha">
          {(control) => (
            <input
              {...control}
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          )}
        </Field>
      </form>
    </ConfirmDialog>
  )
}
