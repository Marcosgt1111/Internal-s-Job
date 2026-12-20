import { ConfirmDialog } from '../../components/ConfirmDialog'
import { api } from '../../lib/api'
import type { Entity } from '../../lib/organization'
import { useSave, type DialogProps } from './useSave'

const texts: Record<Entity, { title: string; rule: string; done: string }> = {
  departments: {
    title: 'Excluir departamento?',
    rule: 'Só dá para excluir um departamento sem times.',
    done: 'Departamento excluído.',
  },
  teams: {
    title: 'Excluir time?',
    rule: 'Só dá para excluir um time sem pessoas, contando as contas desativadas.',
    done: 'Time excluído.',
  },
  positions: {
    title: 'Excluir nível do cargo?',
    rule: 'Só dá para excluir um nível que ninguém usou, nem em uma promoção.',
    done: 'Nível excluído.',
  },
}

type DeleteDialogProps = Pick<DialogProps, 'onSaved' | 'onClose'> & {
  entity: Entity
  id: number
  name: string
}

export function DeleteDialog({ entity, id, name, onSaved, onClose }: DeleteDialogProps) {
  const { pending, error, save } = useSave()
  const { title, rule, done } = texts[entity]

  async function confirm() {
    if (await save(() => api(`/${entity}/${id}`, { method: 'DELETE' }))) onSaved(done)
  }

  return (
    <ConfirmDialog
      title={title}
      confirmLabel="Excluir"
      pending={pending}
      error={error}
      onConfirm={() => void confirm()}
      onClose={onClose}
    >
      <p>
        <strong>{name}</strong> não poderá ser recuperado. {rule}
      </p>
    </ConfirmDialog>
  )
}
