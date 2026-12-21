import { useState } from 'react'
import { Link, NavLink, Outlet, useNavigate } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Logo } from '../components/Logo'
import { Note } from '../components/Note'
import { api, ApiError } from '../lib/api'
import { buttonClass } from '../lib/classes'
import { paths } from '../lib/paths'
import { canManage, homePath, useSession, type Session } from '../lib/session'

function menuFor(session: Session) {
  return [
    ...(canManage(session)
      ? [
          { to: paths.painel, label: 'Painel' },
          { to: paths.colaboradores, label: 'Colaboradores' },
          { to: paths.organizacao, label: 'Organização' },
        ]
      : []),
    ...(session.role === 'admin' ? [{ to: paths.acessos, label: 'Acessos' }] : []),
    // Administradores sem cadastro de colaborador não têm carreira para mostrar.
    ...(session.employeeId === null ? [] : [{ to: paths.meuEspaco, label: 'Meu espaço' }]),
  ]
}

/** Casca das telas internas: menu no topo e a tela atual abaixo. */
export function AppShell() {
  const session = useSession()
  const navigate = useNavigate()
  const [error, setError] = useState('')

  async function logout() {
    setError('')
    try {
      await api('/auth/logout', { method: 'POST' })
      await navigate(paths.entrada, { replace: true })
    } catch (cause) {
      // A sessão continua aberta: a pessoa precisa saber.
      setError(`Você ainda não saiu. ${cause instanceof ApiError ? cause.message : ''}`)
    }
  }

  return (
    <div className="app">
      <a className="skip" href="#conteudo">
        Ir para o conteúdo
      </a>
      <header className="top">
        <Link className="brand brand-logo" to={homePath(session)} aria-label="Internal's Job Site">
          <Logo />
        </Link>
        <nav className="menu" aria-label="Principal">
          {menuFor(session).map((item) => (
            <NavLink key={item.to} to={item.to}>
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="me">
          {canManage(session) && (
            <Link className={buttonClass('solid', 'sm')} to={paths.novoFeedback}>
              Novo feedback
            </Link>
          )}
          <Avatar name={session.name} size="sm" label={session.name} />
          <Button variant="ghost" size="sm" onClick={logout}>
            Sair
          </Button>
        </div>
      </header>
      <main className="wrap" id="conteudo">
        {error && <Note tone="bad">{error}</Note>}
        <Outlet />
      </main>
      <footer className="app-foot">
        <Link to={paths.privacidade}>Privacidade</Link>
      </footer>
    </div>
  )
}
