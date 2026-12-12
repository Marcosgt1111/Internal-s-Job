import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, ApiError } from './api'
import { paths } from './paths'
import { canManage, homePath, requireSession, skipIfLoggedIn, type Session } from './session'

const employee: Session = { name: 'Ana', email: 'ana@empresa.example', role: 'employee', isLeader: false, employeeId: 1 }
const request = { request: new Request('http://localhost/') }

function respond(status: number, body: unknown) {
  vi.stubGlobal('fetch', vi.fn(async () => Response.json(body, { status })))
}

async function failure(promise: Promise<unknown>): Promise<unknown> {
  return promise.then(
    () => expect.unreachable('deveria falhar'),
    (error: unknown) => error,
  )
}

afterEach(() => vi.unstubAllGlobals())

describe('papéis', () => {
  it('leva cada pessoa para a sua tela', () => {
    expect(homePath(employee)).toBe(paths.meuEspaco)
    expect(homePath({ ...employee, isLeader: true })).toBe(paths.painel)
    expect(homePath({ ...employee, role: 'admin' })).toBe(paths.painel)
    expect(canManage(employee)).toBe(false)
  })
})

describe('api', () => {
  it('mostra a mensagem do backend', async () => {
    respond(401, { error: { code: 'invalid_credentials', message: 'E-mail ou senha incorretos.' } })
    const error = await failure(api('/auth/login', { method: 'POST', body: {} }))
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 401, code: 'invalid_credentials', message: 'E-mail ou senha incorretos.' })
  })

  it('explica a falha de conexão e a resposta que não é JSON', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    expect(await failure(api('/x'))).toMatchObject({ status: 0, code: 'network' })
    vi.stubGlobal('fetch', vi.fn(async () => new Response('<html>502</html>', { status: 502 })))
    expect(await failure(api('/x'))).toMatchObject({ status: 502, code: 'unknown' })
  })
})

describe('rotas', () => {
  it('sem sessão, volta para a Entrada', async () => {
    respond(401, { error: { code: 'no_session', message: '' } })
    const response = (await failure(requireSession(request))) as Response
    expect(response.headers.get('Location')).toBe(paths.entrada)
  })

  it('com a API fora, não confunde com sessão vencida', async () => {
    respond(500, { error: { code: 'internal', message: '' } })
    expect(await failure(requireSession(request))).toBeInstanceOf(ApiError)
    expect(await skipIfLoggedIn(request)).toBeNull()
  })

  it('quem já entrou pula a Entrada', async () => {
    respond(200, employee)
    const response = (await failure(skipIfLoggedIn(request))) as Response
    expect(response.headers.get('Location')).toBe(paths.meuEspaco)
  })
})
