import { useState } from 'react'
import { useRevalidator } from 'react-router'
import { api, ApiError, messageOf } from '../lib/api'
import type { ButtonSize } from '../lib/classes'
import { Button } from './Button'
import { ConfirmDialog } from './ConfirmDialog'

type ActivationButtonProps = {
  userId: number
  name: string
  isActive: boolean
  /** Times que ficam sem líder se a conta for desativada. */
  leadsTeams: ReadonlyArray<string>
  size?: ButtonSize
  onChanged: (isActive: boolean) => void
}

/** Desativa ou reativa uma conta, depois de explicar o que acontece. */
export function ActivationButton({ userId, name, isActive, leadsTeams, size, onChanged }: ActivationButtonProps) {
  const { revalidate } = useRevalidator()
  const [open, setOpen] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const label = isActive ? 'Desativar' : 'Reativar'

  async function confirm() {
    setPending(true)
    setError('')
    try {
      await api(`/accounts/${userId}/${isActive ? 'deactivate' : 'reactivate'}`, { method: 'POST' })
      setOpen(false)
      onChanged(!isActive)
    } catch (cause) {
      setError(messageOf(cause))
      if (cause instanceof ApiError && cause.status === 401) void revalidate()
    } finally {
      setPending(false)
    }
  }

  return (
    <>
      <Button
        variant="ghost"
        size={size}
        aria-label={`${label} conta: ${name}`}
        onClick={() => {
          setError('')
          setOpen(true)
        }}
      >
        {label}
      </Button>
      {open && (
        <ConfirmDialog
          title={`${label} a conta de ${name}?`}
          confirmLabel={label}
          pending={pending}
          error={error}
          onConfirm={() => void confirm()}
          onClose={() => setOpen(false)}
        >
          {isActive ? (
            <>
              <p>
                A pessoa sai do sistema na hora e não consegue mais entrar. O link de senha pendente é cancelado. O
                histórico continua guardado.
              </p>
              {leadsTeams.length > 0 && (
                <p>
                  <strong>
                    {leadsTeams.length === 1 ? 'Este time fica' : 'Estes times ficam'} sem líder: {leadsTeams.join(', ')}.
                  </strong>{' '}
                  Os feedbacks passam a ser feitos pela administração. Reativar a conta não devolve a liderança.
                </p>
              )}
            </>
          ) : (
            <p>
              A pessoa volta a entrar com a senha que já tinha, se havia uma. Para criar ou trocar a senha, gere um link
              na tela Acessos. A liderança de times não volta sozinha.
            </p>
          )}
        </ConfirmDialog>
      )}
    </>
  )
}
