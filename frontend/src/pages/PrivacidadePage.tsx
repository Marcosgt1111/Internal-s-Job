import { Link } from 'react-router'
import { Logo } from '../components/Logo'
import { paths } from '../lib/paths'
import { privacyContact, privacySections, privacyVersion } from '../lib/privacy'
import '../styles/entrada.css'

/** Aviso de privacidade (LGPD). Aberto a qualquer pessoa, com ou sem login. */
export function PrivacidadePage() {
  return (
    <div className="entrada">
      <header className="nav">
        <Link className="brand-logo" to={paths.entrada} aria-label="Internal's Job Site">
          <Logo />
        </Link>
        <span>Acesso interno</span>
      </header>
      <main className="slide privacidade">
        <article className="panel">
          <h1>Privacidade</h1>
          <p className="hint">Como a Marking trata os seus dados neste sistema. Versão de {privacyVersion}.</p>
          {privacySections.map((section) => (
            <section key={section.title}>
              <h2>{section.title}</h2>
              <ul>
                {section.items.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            </section>
          ))}
          <section>
            <h2>Contato</h2>
            <p>
              Encarregado pelo tratamento de dados da Marking: telefone {privacyContact}{' '}
              <span className="hint">(número provisório, a substituir)</span>.
            </p>
          </section>
        </article>
      </main>
    </div>
  )
}
