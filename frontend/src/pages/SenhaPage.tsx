import { useEffect, useId, useState, type FormEvent, type ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'
import { api, ApiError } from '../lib/api'
import { tokenFromHash } from '../lib/passwordLink'
import { paths } from '../lib/paths'
import '../styles/entrada.css'

type LinkOwner = { name: string; email: string; isInvite: boolean }

const minLength = 12
const unexpected = 'Algo deu errado. Tente de novo em instantes.'

/** Criar a senha a partir do link de convite ou de redefinição. Não exige sessão. */
export function SenhaPage() {
  const token = tokenFromHash(useLocation().hash)
  return (
    <div className="entrada">
      <header className="nav">
        <Link className="brand-logo" to={paths.entrada} aria-label="Internal's Job Site">
          <Logo />
        </Link>
        <span>Acesso interno</span>
      </header>
      <main className="slide hero senha">
        {/* A key recomeça do zero se a pessoa colar outro link na mesma aba. */}
        <PasswordPanel key={token} token={token} />
      </main>
    </div>
  )
}

function PasswordPanel({ token }: { token: string }) {
  const [owner, setOwner] = useState<LinkOwner | null>(null)
  const [failure, setFailure] = useState<ApiError | null>(null)
  const [attempt, setAttempt] = useState(0)
  const [done, setDone] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    api<LinkOwner>('/auth/password-link/check', { method: 'POST', body: { token }, signal: controller.signal })
      .then(setOwner)
      .catch((cause: unknown) => {
        if (controller.signal.aborted) return
        setFailure(cause instanceof ApiError ? cause : new ApiError(0, 'unknown', unexpected))
      })
    return () => controller.abort()
  }, [token, attempt])

  if (done) {
    return (
      <Panel title="Senha salva" role="status">
        <p>Pronto. Agora entre com o seu e-mail e a senha nova.</p>
        <Link className="pill" to={paths.entrada}>
          Ir para o login
        </Link>
      </Panel>
    )
  }
  if (failure?.code === 'invalid_link') {
    return (
      <Panel title="Link inválido" role="alert">
        <p>{failure.message}</p>
        <p className="hint">Peça um novo link ao RH.</p>
      </Panel>
    )
  }
  if (failure) {
    return (
      <Panel title="Não conseguimos conferir o link" role="alert">
        <p>{failure.message}</p>
        <button
          className="pill"
          type="button"
          onClick={() => {
            setFailure(null)
            setAttempt(attempt + 1)
          }}
        >
          Tentar novamente
        </button>
      </Panel>
    )
  }
  if (!owner) {
    return (
      <Panel title="Conferindo o link..." role="status">
        <p>Só um instante.</p>
      </Panel>
    )
  }
  return <PasswordForm token={token} owner={owner} onDone={() => setDone(true)} onInvalid={setFailure} />
}

function Panel({ title, role, children }: { title: string; role: 'status' | 'alert'; children: ReactNode }) {
  return (
    <div className="panel" role={role}>
      <h1>{title}</h1>
      {children}
    </div>
  )
}

type PasswordFormProps = {
  token: string
  owner: LinkOwner
  onDone: () => void
  onInvalid: (error: ApiError) => void
}

function PasswordForm({ token, owner, onDone, onInvalid }: PasswordFormProps) {
  const id = useId()
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (pending) return
    const data = new FormData(event.currentTarget)
    const password = String(data.get('password'))
    if (password !== data.get('confirmation')) {
      setError('As duas senhas não são iguais.')
      return
    }
    setError('')
    setPending(true)
    try {
      await api('/auth/password', { method: 'POST', body: { token, password } })
      onDone()
    } catch (cause) {
      if (cause instanceof ApiError && cause.code === 'invalid_link') {
        onInvalid(cause)
        return
      }
      setError(cause instanceof ApiError ? cause.message : unexpected)
      setPending(false)
    }
  }

  return (
    <form className="panel" aria-labelledby={`${id}-title`} onSubmit={submit}>
      <h1 id={`${id}-title`}>{owner.isInvite ? 'Crie a sua senha' : 'Escolha uma senha nova'}</h1>
      <p>Olá, {owner.name}.</p>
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
        {/* Só leitura: serve para o gerenciador de senhas saber de quem é a conta. */}
        <input id={`${id}-email`} type="email" autoComplete="username" value={owner.email} readOnly />
      </div>
      <div className="entry">
        <label className="lbl" htmlFor={`${id}-password`}>
          Senha nova
        </label>
        <input
          id={`${id}-password`}
          name="password"
          type="password"
          autoComplete="new-password"
          minLength={minLength}
          aria-describedby={`${id}-help`}
          required
        />
        <span className="help" id={`${id}-help`}>
          {minLength} caracteres ou mais. Uma frase curta funciona bem.
        </span>
      </div>
      <div className="entry">
        <label className="lbl" htmlFor={`${id}-confirmation`}>
          Repita a senha
        </label>
        <input
          id={`${id}-confirmation`}
          name="confirmation"
          type="password"
          autoComplete="new-password"
          required
        />
      </div>
      <button className="pill" type="submit" aria-disabled={pending}>
        {pending ? 'Salvando...' : 'Salvar senha'}
      </button>
    </form>
  )
}
