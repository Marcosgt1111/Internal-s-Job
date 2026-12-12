import { Link } from 'react-router'
import { Logo } from '../components/Logo'
import { buttonClass } from '../lib/classes'
import { paths } from '../lib/paths'

/** Entrada provisória. A tela completa, com login, chega na etapa 3. */
export function EntradaPage() {
  return (
    <main className="gate app">
      <Logo size="xl" alt="Internal's Job Site" />
      <p>Enxergue quem já está aqui.</p>
      <Link className={buttonClass()} to={paths.painel}>
        Abrir o painel
      </Link>
    </main>
  )
}
