import { Link, NavLink, Outlet } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Logo } from '../components/Logo'
import { buttonClass } from '../lib/classes'
import { paths } from '../lib/paths'

const menu = [
  { to: paths.painel, label: 'Painel' },
  { to: paths.colaboradores, label: 'Colaboradores' },
  { to: paths.organizacao, label: 'Organização' },
  { to: paths.meuEspaco, label: 'Meu espaço' },
]

// Provisório: nome fictício do protótipo. Na etapa 6 vem da sessão que o backend devolver;
// nada sobre a pessoa logada é guardado no navegador.
const placeholderUser = { name: 'Marina Lopes', label: 'Marina Lopes, administradora' }

/** Casca das telas internas: menu no topo e a tela atual abaixo. */
export function AppShell() {
  return (
    <div className="app">
      <a className="skip" href="#conteudo">
        Ir para o conteúdo
      </a>
      <header className="top">
        <Link className="brand brand-logo" to={paths.painel} aria-label="Internal's Job Site">
          <Logo />
        </Link>
        <nav className="menu" aria-label="Principal">
          {menu.map((item) => (
            <NavLink key={item.to} to={item.to}>
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="me">
          <Link className={buttonClass('solid', 'sm')} to={paths.novoFeedback}>
            Novo feedback
          </Link>
          <Avatar name={placeholderUser.name} size="sm" label={placeholderUser.label} />
        </div>
      </header>
      <main className="wrap" id="conteudo">
        <Outlet />
      </main>
    </div>
  )
}
