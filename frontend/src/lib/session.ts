import { redirect, useRouteLoaderData } from 'react-router'
import { api, ApiError } from './api'
import { paths } from './paths'

/** Pessoa logada, como o backend informa. Fica só na memória da página. */
export type Session = {
  name: string
  email: string
  role: 'admin' | 'employee'
  isLeader: boolean
  employeeId: number | null
}

/** Rota que carrega a sessão para todas as telas internas. */
export const sessionRouteId = 'app'

/** Administradores e líderes veem as telas de gestão. O backend confere de novo em cada resposta. */
export function canManage(session: Session): boolean {
  return session.role === 'admin' || session.isLeader
}

export function homePath(session: Session): string {
  return canManage(session) ? paths.painel : paths.meuEspaco
}

async function fetchSession(signal: AbortSignal): Promise<Session | null> {
  try {
    return await api<Session>('/auth/session', { signal })
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) return null
    throw error
  }
}

/** Telas internas: sem sessão, volta para a Entrada. */
export async function requireSession({ request }: { request: Request }): Promise<Session> {
  const session = await fetchSession(request.signal)
  if (!session) throw redirect(paths.entrada)
  return session
}

/** Entrada: quem já tem sessão vai direto para a sua tela. Com a API fora, o login ainda aparece. */
export async function skipIfLoggedIn({ request }: { request: Request }): Promise<null> {
  const session = await fetchSession(request.signal).catch(() => null)
  if (session) throw redirect(homePath(session))
  return null
}

export function useSession(): Session {
  const session = useRouteLoaderData<Session>(sessionRouteId)
  if (!session) throw new Error('useSession só funciona nas telas internas')
  return session
}
