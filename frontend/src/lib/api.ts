/** Erro com uma mensagem pronta para mostrar à pessoa. O status 0 indica falha de conexão. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

const connectionMessage = 'Não conseguimos falar com o servidor. Tente de novo em instantes.'
/** Texto do erro para mostrar à pessoa. */
export function messageOf(cause: unknown): string {
  return cause instanceof ApiError ? cause.message : 'Algo deu errado. Tente de novo em instantes.'
}

/** Espera máxima por uma resposta, para a tela não ficar parada com o servidor fora. */
const timeoutMs = 15_000

type ApiOptions = {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  signal?: AbortSignal
}

/** Chama a API e devolve o JSON da resposta. O cookie de sessão vai junto, sem passar pelo código. */
export async function api<T>(path: string, { method = 'GET', body, signal }: ApiOptions = {}): Promise<T> {
  const timeout = AbortSignal.timeout(timeoutMs)
  let response: Response
  try {
    response = await fetch(`/api${path}`, {
      method,
      signal: signal ? AbortSignal.any([signal, timeout]) : timeout,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch (error) {
    if (signal?.aborted) throw error
    throw new ApiError(0, 'network', connectionMessage)
  }

  if (response.status === 204) return undefined as T
  const data: unknown = await response.json().catch(() => null)
  if (response.ok && data !== null) return data as T

  const detail = (data as { error?: { code?: string; message?: string } } | null)?.error
  throw new ApiError(response.status, detail?.code ?? 'unknown', detail?.message ?? connectionMessage)
}
