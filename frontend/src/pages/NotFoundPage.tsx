import { Link } from 'react-router'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { buttonClass } from '../lib/classes'
import { paths } from '../lib/paths'

export function NotFoundPage() {
  return (
    <>
      <PageHeader eyebrow="Erro 404" title="Página não encontrada" />
      <Card label="Página não encontrada">
        <EmptyState
          icon="search"
          title="Este endereço não existe"
          action={
            <Link className={buttonClass('ghost', 'sm')} to={paths.painel}>
              Voltar ao painel
            </Link>
          }
        >
          O link pode estar errado ou a página pode ter sido movida.
        </EmptyState>
      </Card>
    </>
  )
}
