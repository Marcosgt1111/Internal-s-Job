import { useId, useLayoutEffect, useRef, type ReactNode } from 'react'

type DialogFrameProps = {
  title: string
  /** Enquanto salva, Esc não fecha. */
  pending?: boolean
  onClose: () => void
  children: ReactNode
}

/** Janela sobre a tela. Abre ao ser montada; Esc fecha. */
export function DialogFrame({ title, pending = false, onClose, children }: DialogFrameProps) {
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
    </dialog>
  )
}
