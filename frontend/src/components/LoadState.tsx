import type { ApiError } from '../lib/api'
import { Button } from './Button'
import { Card } from './Card'
import { EmptyState } from './EmptyState'
import { Skeleton } from './Skeleton'

type LoadStateProps = {
  /** O que está sendo carregado, por exemplo "os colaboradores". */
  what: string
  error: ApiError | undefined
  onRetry: () => void
}

/** Lugar dos dados enquanto eles carregam ou quando a busca falha. */
export function LoadState({ what, error, onRetry }: LoadStateProps) {
  if (!error) {
    return (
      <div className="card" role="status" aria-busy="true" aria-label={`Carregando ${what}`}>
        <Skeleton width="60%" />
        <Skeleton width="40%" shape="thin" />
      </div>
    )
  }
  return (
    <Card label="Erro">
      <EmptyState
        icon="overdue"
        tone="bad"
        title={`Não conseguimos carregar ${what}`}
        action={
          <Button variant="ghost" size="sm" onClick={onRetry}>
            Tentar novamente
          </Button>
        }
      >
        {error.message}
      </EmptyState>
    </Card>
  )
}
