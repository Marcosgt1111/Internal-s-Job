import { useEffect, useId, useRef, useState } from 'react'
import { useRevalidator } from 'react-router'
import { ActivationButton } from '../components/ActivationButton'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { DataTable, type Column } from '../components/DataTable'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { Skeleton } from '../components/Skeleton'
import { api, ApiError, messageOf } from '../lib/api'
import {
  accessView,
  checkedPasswordLink,
  formatDeadline,
  linkActionLabel,
  searchAccounts,
  type Account,
} from '../lib/passwordLink'
import { useSession } from '../lib/session'

type NewLink = { account: Account; url: string; expiresAt: string }

/** Acessos: o administrador gera o link de convite ou de redefinição e o entrega à pessoa. */
export function AcessosPage() {
  const session = useSession()
  const { revalidate } = useRevalidator()
  const [accounts, setAccounts] = useState<Account[] | null>(null)
  const [loadError, setLoadError] = useState('')
  const [attempt, setAttempt] = useState(0)
  const [error, setError] = useState('')
  const [query, setQuery] = useState('')
  const [pendingId, setPendingId] = useState<number | null>(null)
  const [link, setLink] = useState<NewLink | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    api<Account[]>('/accounts', { signal: controller.signal })
      .then(setAccounts)
      .catch((cause: unknown) => {
        if (!controller.signal.aborted) setLoadError(messageOf(cause))
      })
    return () => controller.abort()
  }, [attempt])

  // O link pendente é cancelado e a liderança não volta: igual ao que o backend faz.
  function changeActivation(account: Account, isActive: boolean) {
    if (link?.account.id === account.id) setLink(null)
    setAccounts((current) =>
      current?.map((item) =>
        item.id === account.id ? { ...item, isActive, linkExpiresAt: null, leadsTeams: [] } : item,
      ) ?? null,
    )
  }

  function retry() {
    setLoadError('')
    setAttempt(attempt + 1)
  }

  async function generate(account: Account) {
    if (pendingId !== null) return
    setError('')
    setLink(null)
    setPendingId(account.id)
    try {
      const { url, expiresAt } = await api<{ url: string; expiresAt: string }>(
        `/accounts/${account.id}/password-link`,
        { method: 'POST' },
      )
      const checked = checkedPasswordLink(url)
      if (!checked) throw new Error('link inválido')
      setLink({ account, url: checked, expiresAt })
      setAccounts((current) =>
        current?.map((item) => (item.id === account.id ? { ...item, linkExpiresAt: expiresAt } : item)) ?? null,
      )
    } catch (cause) {
      setError(messageOf(cause))
      // Sessão vencida: consultar de novo leva para a Entrada.
      if (cause instanceof ApiError && cause.status === 401) void revalidate()
    } finally {
      setPendingId(null)
    }
  }

  const columns: Column<Account>[] = [
    {
      key: 'name',
      header: 'Nome',
      cell: (account) => (
        <span className="name">
          <Avatar name={account.name} size="sm" />
          {account.name}
        </span>
      ),
    },
    { key: 'email', header: 'E-mail', muted: true, cell: (account) => account.email },
    {
      key: 'role',
      header: 'Papel',
      muted: true,
      cell: (account) => (account.role === 'admin' ? 'Administrador' : 'Colaborador'),
    },
    { key: 'access', header: 'Acesso', cell: (account) => <AccessStatus account={account} /> },
    {
      key: 'action',
      header: 'Link de senha',
      cell: (account) => {
        if (account.email === session.email) return <span className="muted small">Sua conta</span>
        if (!account.isActive) return <span className="muted small">Indisponível</span>
        const label = linkActionLabel(account)
        return (
          <Button
            variant="ghost"
            size="sm"
            aria-label={`${label}: ${account.name}`}
            aria-disabled={pendingId !== null}
            onClick={() => void generate(account)}
          >
            {pendingId === account.id ? 'Gerando...' : label}
          </Button>
        )
      },
    },
    {
      key: 'activation',
      header: 'Conta',
      cell: (account) =>
        account.email === session.email ? null : (
          <ActivationButton
            userId={account.id}
            name={account.name}
            isActive={account.isActive}
            leadsTeams={account.leadsTeams}
            size="sm"
            onChanged={(isActive) => changeActivation(account, isActive)}
          />
        ),
    },
  ]

  const found = accounts && searchAccounts(accounts, query)

  return (
    <>
      <PageHeader
        eyebrow="Administração"
        title="Acessos"
        sub="Gere o link para a pessoa criar ou trocar a senha, entregue por um canal seguro e desative quem saiu."
      />
      {error && <Note tone="bad">{error}</Note>}
      {link && <LinkCard key={link.url} link={link} onClose={() => setLink(null)} />}

      {loadError && (
        <Card label="Erro">
          <EmptyState
            icon="overdue"
            tone="bad"
            title="Não conseguimos carregar as contas"
            action={
              <Button variant="ghost" size="sm" onClick={retry}>
                Tentar novamente
              </Button>
            }
          >
            {loadError}
          </EmptyState>
        </Card>
      )}
      {!loadError && !found && (
        <div className="card" role="status" aria-busy="true" aria-label="Carregando contas">
          <Skeleton width="60%" />
          <Skeleton width="40%" shape="thin" />
        </div>
      )}
      {!loadError && found && (
        <>
          <div className="filters">
            <Field label="Buscar">
              {(control) => (
                <input
                  {...control}
                  type="search"
                  placeholder="Nome ou e-mail"
                  autoComplete="off"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                />
              )}
            </Field>
          </div>
          {found.length > 0 ? (
            <DataTable caption="Contas e acessos" columns={columns} rows={found} rowKey={(row) => String(row.id)} />
          ) : (
            <Card label="Nenhum resultado">
              <EmptyState icon="search" title="Nenhuma conta encontrada">
                Confira o nome ou o e-mail digitado.
              </EmptyState>
            </Card>
          )}
        </>
      )}
    </>
  )
}

function AccessStatus({ account }: { account: Account }) {
  const view = accessView(account)
  return (
    <span className="next">
      <span className={`st ${view.className}`}>
        <Icon name={view.icon} className="" />
        {view.label}
      </span>
      {account.isActive && account.linkExpiresAt && <small>Vale até {formatDeadline(account.linkExpiresAt)}</small>}
    </span>
  )
}

/** Link recém-gerado. Só aparece aqui, uma vez: o banco não guarda o token. */
function LinkCard({ link, onClose }: { link: NewLink; onClose: () => void }) {
  const id = useId()
  const input = useRef<HTMLInputElement>(null)
  const [copyMessage, setCopyMessage] = useState('')

  // O botão clicado fica na tabela, abaixo: leva o foco e a tela até o link.
  useEffect(() => input.current?.focus(), [])

  async function copy() {
    try {
      await navigator.clipboard.writeText(link.url)
      setCopyMessage('Link copiado.')
    } catch {
      input.current?.select()
      setCopyMessage('Não foi possível copiar sozinho. O link está selecionado: use Ctrl+C.')
    }
  }

  return (
    <Card
      className="link-card"
      title={`${link.account.hasPassword ? 'Redefinição de senha' : 'Convite'} de ${link.account.name}`}
    >
      <div className="form">
        <div className="field">
          <label htmlFor={id}>Link de uso único</label>
          <input
            ref={input}
            id={id}
            type="text"
            readOnly
            value={link.url}
            aria-describedby={`${id}-help`}
            onFocus={(event) => event.target.select()}
          />
          <span className="help" id={`${id}-help`}>
            Vale até {formatDeadline(link.expiresAt)}. Ele não será mostrado de novo. Entregue só a {link.account.name}:
            quem tiver o link define a senha.
          </span>
        </div>
        <div className="actions">
          <Button size="sm" onClick={() => void copy()}>
            Copiar link
          </Button>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Fechar
          </Button>
        </div>
        <p className="small muted copy-status" role="status">
          {copyMessage}
        </p>
      </div>
    </Card>
  )
}
