import { Link } from 'react-router'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { PageHeader } from '../components/PageHeader'
import { buttonClass } from '../lib/classes'
import { homePath, useSession } from '../lib/session'

export function NotFoundPage() {
  const session = useSession()
  return (
    <>
      <PageHeader eyebrow="Erro 404" title="Página não encontrada" />
      <Card label="Página não encontrada">
        <EmptyState
          icon="search"
          title="Este endereço não existe"
          action={
            <Link className={buttonClass('ghost', 'sm')} to={homePath(session)}>
              Voltar ao início
            </Link>
          }
        >
          O link pode estar errado ou a página pode ter sido movida.
        </EmptyState>
      </Card>
    </>
  )
}
