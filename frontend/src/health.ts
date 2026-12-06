export type HealthState = 'checking' | 'ok' | 'error'

export type HealthResponse = {
  status?: string
  database?: string
}

export function toHealthState(response: HealthResponse | null): HealthState {
  return response?.status === 'ok' && response.database === 'ok' ? 'ok' : 'error'
}

export function healthMessage(state: HealthState): string {
  const messages: Record<HealthState, string> = {
    checking: 'Verificando a API...',
    ok: 'API e banco de dados conectados.',
    error: 'Não foi possível conectar à API.',
  }
  return messages[state]
}
