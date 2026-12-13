import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'
import { Button } from './Button'
import { Note } from './Note'

type ConfirmDialogProps = {
  title: string
  confirmLabel: string
  pending: boolean
  error: string
  onConfirm: () => void
  onClose: () => void
  children: ReactNode
}

/** Confirmação antes de uma ação com consequências. Abre ao ser montada; Esc e Cancelar fecham. */
export function ConfirmDialog({ title, confirmLabel, pending, error, onConfirm, onClose, children }: ConfirmDialogProps) {
  const titleId = useId()
  const dialog = useRef<HTMLDialogElement>(null)

  // showModal prende o foco na janela, e close o devolve ao botão de origem. Isso só funciona
  // com a janela ainda na página: por isso useLayoutEffect, que limpa antes de ela sair.
  useLayoutEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => element?.close()
  }, [])

  return (
    <dialog
      ref={dialog}
      className="card dialog"
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault()
        if (!pending) onClose()
      }}
    >
      <h2 id={titleId}>{title}</h2>
      {children}
      {error && <Note tone="bad">{error}</Note>}
      <div className="actions">
        <Button variant="ghost" aria-disabled={pending} onClick={() => !pending && onClose()}>
          Cancelar
        </Button>
        <Button aria-disabled={pending} onClick={() => !pending && onConfirm()}>
          {pending ? 'Salvando...' : confirmLabel}
        </Button>
      </div>
    </dialog>
  )
}
