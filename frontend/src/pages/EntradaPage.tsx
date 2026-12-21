import type { CSSProperties } from 'react'
import { Link } from 'react-router'
import { Logo } from '../components/Logo'
import { paths } from '../lib/paths'
import { useReveal } from '../lib/useReveal'
import { DotWave } from './entrada/DotWave'
import { LoginForm } from './entrada/LoginForm'
import '../styles/entrada.css'

const cycle = Array.from({ length: 9 }, (_, index) => ({
  month: `Mês ${index * 6}`,
  label: index === 0 ? 'Admissão' : `Feedback ${index}`,
}))

const pillars = [
  { title: 'Enxergar', text: 'Cada pessoa com cargo, nível, time e área de estudo.' },
  { title: 'Avaliar', text: 'Feedbacks com nota, entregas e pontos a desenvolver.' },
  { title: 'Promover', text: 'Histórico de carreira para decisões mais justas.' },
  { title: 'Recolocar', text: 'Talento realocado por dentro, antes de um desligamento.' },
]

/** Posição do item na sequência de animação. */
function order(index: number) {
  return { '--i': index } as CSSProperties
}

/** Entrada: apresenta o produto e abre a sessão. */
export function EntradaPage() {
  const ref = useReveal<HTMLDivElement>()

  return (
    <div className="entrada" ref={ref}>
      <header className="nav">
        <Link className="brand-logo" to={paths.entrada} aria-label="Internal's Job Site">
          <Logo />
        </Link>
        <span>Acesso interno</span>
      </header>

      <main>
        <section className="slide hero">
          <DotWave />
          <div className="hero-in">
            <div className="hero-out">
              <h1 className="disp heat">Enxergue quem já está aqui</h1>
            </div>
          </div>
          <div className="hero-row">
            <p className="lead" data-m>
              Antes de procurar fora, descubra, desenvolva e promova o talento que a empresa já tem.
            </p>
            <LoginForm />
          </div>
        </section>

        <section className="slide cycle" aria-labelledby="ciclo">
          <h2 className="disp" id="ciclo" data-m>
            Um feedback a cada 6 meses
          </h2>
          <p>O alerta chega antes do prazo, e cada conversa fica no histórico da pessoa.</p>
          <ol className="rings">
            {cycle.map((step, index) => (
              <li className="ring" key={step.month} style={order(index)}>
                <b>{step.month}</b>
                <span>{step.label}</span>
              </li>
            ))}
          </ol>
        </section>

        <section className="slide pillars" aria-label="Como funciona">
          {pillars.map((pillar) => (
            <div className="rule" key={pillar.title}>
              <h2 className="disp sweep">{pillar.title}</h2>
              <p>{pillar.text}</p>
            </div>
          ))}
        </section>
      </main>

      <footer className="slide foot">
        <div className="ft-rings" aria-hidden="true" data-m>
          {[0, 1, 2, 3].map((index) => (
            <span key={index} style={order(index)} />
          ))}
        </div>
        <Logo size="xl" alt="Internal's Job Site" />
        <p className="rule">Carreira e desempenho para times internos</p>
        <Link className="privacy-link" to={paths.privacidade}>
          Privacidade
        </Link>
      </footer>
    </div>
  )
}
