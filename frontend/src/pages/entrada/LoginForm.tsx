import { useId, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { Icon } from '../../components/Icon'
import { api, ApiError } from '../../lib/api'
import { homePath, type Session } from '../../lib/session'

export function LoginForm() {
  const id = useId()
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending) return
    const form = event.currentTarget
    const data = new FormData(form)
    setError('')
    setPending(true)
    try {
      const session = await api<Session>('/auth/login', {
        method: 'POST',
        body: { email: data.get('email'), password: data.get('password') },
      })
      await navigate(homePath(session), { replace: true })
    } catch (cause) {
      setError(cause instanceof ApiError ? cause.message : 'Algo deu errado. Tente de novo em instantes.')
      setPending(false)
      const password = form.elements.namedItem('password') as HTMLInputElement
      password.value = ''
      password.focus()
    }
  }

  return (
    <form className="panel" data-m aria-labelledby={`${id}-title`} onSubmit={submit}>
      <h2 id={`${id}-title`}>Entre na sua conta</h2>
      {/* Sempre presente, para o leitor de tela anunciar o erro quando ele surgir. */}
      <div role="alert">
        {error && (
          <p className="alert">
            <Icon name="overdue" />
            {error}
          </p>
        )}
      </div>
      <div className="entry">
        <label className="lbl" htmlFor={`${id}-email`}>
          E-mail corporativo
        </label>
        <input id={`${id}-email`} name="email" type="email" autoComplete="username" required />
      </div>
      <div className="entry">
        <label className="lbl" htmlFor={`${id}-password`}>
          Senha
        </label>
        <input id={`${id}-password`} name="password" type="password" autoComplete="current-password" required />
      </div>
      <button className="pill" type="submit" aria-disabled={pending}>
        {pending ? 'Entrando...' : 'Entrar'}
      </button>
      <p className="hint">Esqueceu a senha? Fale com o RH.</p>
    </form>
  )
}
