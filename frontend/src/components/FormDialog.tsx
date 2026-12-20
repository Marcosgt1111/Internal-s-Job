import { useEffect, useRef, type ReactNode } from 'react'
import { Button } from './Button'
import { DialogFrame } from './DialogFrame'
import { Note } from './Note'

type FormDialogProps = {
  title: string
  submitLabel: string
  pending: boolean
  /** Erros dos campos. O foco vai ao primeiro campo com erro a cada envio recusado. */
  errors: object
  /** Erro que não é de um campo. */
  error: string
  /** Aparece junto do erro quando os dados da tela ficaram velhos. */
  onReload?: () => void
  /** Ação de excluir, separada das demais. */
  onDelete?: () => void
  deleteLabel?: string
  onSubmit: () => void
  onClose: () => void
  children: ReactNode
}

/** Formulário curto em uma janela. Enter envia. */
export function FormDialog(props: FormDialogProps) {
  const { title, submitLabel, pending, errors, error, onReload, onDelete, deleteLabel, onSubmit, onClose, children } = props
  const form = useRef<HTMLFormElement>(null)

  useEffect(() => {
    form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  }, [errors])

  return (
    <DialogFrame title={title} pending={pending} onClose={onClose}>
      <form
        ref={form}
        noValidate
        onSubmit={(event) => {
          event.preventDefault()
          if (!pending) onSubmit()
        }}
      >
        {children}
        {error && (
          <Note tone="bad">
            {error}{' '}
            {onReload && (
              <button type="button" className="link" onClick={onReload}>
                Carregar dados atuais
              </button>
            )}
          </Note>
        )}
        <div className="actions">
          {onDelete && (
            <button type="button" className="link start" aria-disabled={pending} onClick={() => !pending && onDelete()}>
              {deleteLabel}
            </button>
          )}
          <Button variant="ghost" aria-disabled={pending} onClick={() => !pending && onClose()}>
            Cancelar
          </Button>
          <Button type="submit" aria-disabled={pending}>
            {pending ? 'Salvando...' : submitLabel}
          </Button>
        </div>
      </form>
    </DialogFrame>
  )
}
