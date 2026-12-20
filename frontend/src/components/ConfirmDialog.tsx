import type { ReactNode } from 'react'
import { Button } from './Button'
import { DialogFrame } from './DialogFrame'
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
  return (
    <DialogFrame title={title} pending={pending} onClose={onClose}>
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
    </DialogFrame>
  )
}
