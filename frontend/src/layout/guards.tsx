import { Navigate, Outlet, useRevalidator } from 'react-router'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { paths } from '../lib/paths'
import { canManage, homePath, useSession } from '../lib/session'

/** Telas de gestão. É só organização da navegação: os dados são protegidos no backend. */
export function ManagerOnly() {
  return canManage(useSession()) ? <Outlet /> : <Navigate to={paths.meuEspaco} replace />
}

/** Telas só de administradores. O backend confere de novo em cada resposta. */
export function AdminOnly() {
  const session = useSession()
  return session.role === 'admin' ? <Outlet /> : <Navigate to={homePath(session)} replace />
}

/** Meu espaço: administradores sem cadastro de colaborador não têm o que ver ali. */
export function EmployeeOnly() {
  const session = useSession()
  return session.employeeId === null ? <Navigate to={homePath(session)} replace /> : <Outlet />
}

/** Primeira abertura da página, enquanto a sessão é consultada. */
export function Loading() {
  return (
    <div className="app">
      <p className="wrap muted" role="status">
        Carregando...
      </p>
    </div>
  )
}

/** Mostrada quando a sessão não pôde ser consultada (API fora, por exemplo). */
export function ShellError() {
  const { revalidate, state } = useRevalidator()
  return (
    <div className="app">
      <main className="wrap">
        <Card label="Erro">
          <EmptyState
            icon="overdue"
            title="Não conseguimos carregar os dados"
            action={
              <Button variant="ghost" size="sm" disabled={state === 'loading'} onClick={() => void revalidate()}>
                Tentar novamente
              </Button>
            }
          >
            A conexão com o servidor falhou. Seus registros estão salvos. Tente de novo em instantes.
          </EmptyState>
        </Card>
      </main>
    </div>
  )
}
