import { Link } from 'react-router'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { buttonClass } from '../lib/classes'
import { paths } from '../lib/paths'

type PlaceholderPageProps = {
  eyebrow: string
  title: string
}

/** Marca o lugar de uma tela que ainda será construída (etapa 3). */
export function PlaceholderPage({ eyebrow, title }: PlaceholderPageProps) {
  return (
    <>
      <PageHeader eyebrow={eyebrow} title={title} />
      <Card label={title}>
        <EmptyState
          icon="info"
          title="Tela em construção"
          action={
            <Link className={buttonClass('ghost', 'sm')} to={paths.componentes}>
              Ver componentes
            </Link>
          }
        >
          A rota e a casca já estão prontas. O conteúdo desta tela entra na próxima etapa.
        </EmptyState>
      </Card>
    </>
  )
}
