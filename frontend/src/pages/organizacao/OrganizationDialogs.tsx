import { Button } from '../../components/Button'
import { DialogFrame } from '../../components/DialogFrame'
import { positionLabel } from '../../lib/employees'
import type { Level } from '../../lib/level'
import type { Entity, Organization } from '../../lib/organization'
import { DeleteDialog } from './DeleteDialog'
import { DepartmentDialog } from './DepartmentDialog'
import { PositionDialog } from './PositionDialog'
import { SalaryDialog } from './SalaryDialog'
import { TeamDialog } from './TeamDialog'
import type { DialogProps } from './useSave'

/** Janela aberta. Guarda só os ids: os dados vêm sempre da última resposta da API. */
export type OpenDialog =
  | { kind: 'department'; id?: number }
  | { kind: 'team'; departmentId: number; id?: number }
  | { kind: 'position'; title?: string; level?: Level }
  | { kind: 'salary'; id: number }
  | { kind: 'delete'; entity: Entity; id: number; name: string }

type OrganizationDialogsProps = DialogProps & {
  data: Organization
  dialog: OpenDialog
  onOpen: (dialog: OpenDialog) => void
  onPositionCreated: (title: string) => void
}

/**
 * A janela aberta, com os dados atuais do item. A key muda com a versão dele: depois de "Carregar
 * dados atuais", o formulário recomeça com o que está salvo.
 */
export function OrganizationDialogs({ data, dialog, onOpen, onPositionCreated, ...actions }: OrganizationDialogsProps) {
  const { departments, positions } = data
  switch (dialog.kind) {
    case 'department': {
      if (dialog.id === undefined) return <DepartmentDialog {...actions} />
      const department = departments.find(({ id }) => id === dialog.id)
      if (!department) return <GoneDialog onClose={actions.onClose} />
      const { id, name, updatedAt } = department
      return (
        <DepartmentDialog
          key={updatedAt}
          {...actions}
          department={department}
          onDelete={() => onOpen({ kind: 'delete', entity: 'departments', id, name })}
        />
      )
    }
    case 'team': {
      if (dialog.id === undefined) {
        return <TeamDialog {...actions} departments={departments} departmentId={dialog.departmentId} />
      }
      // Procura em todos: o time pode ter mudado de departamento.
      const department = departments.find(({ teams }) => teams.some(({ id }) => id === dialog.id))
      const team = department?.teams.find(({ id }) => id === dialog.id)
      if (!department || !team) return <GoneDialog onClose={actions.onClose} />
      const { id, name, admin } = team
      return (
        <TeamDialog
          key={admin?.updatedAt}
          {...actions}
          departments={departments}
          departmentId={department.id}
          team={team}
          onDelete={() => onOpen({ kind: 'delete', entity: 'teams', id, name })}
        />
      )
    }
    case 'position':
      return (
        <PositionDialog
          title={dialog.title}
          level={dialog.level}
          onSaved={(notice, title) => {
            onPositionCreated(title)
            actions.onSaved(notice)
          }}
          onClose={actions.onClose}
        />
      )
    case 'salary': {
      const found = positions
        .flatMap(({ title, levels }) => levels.map((level) => ({ title, ...level })))
        .find(({ admin }) => admin?.id === dialog.id)
      if (!found?.admin) return <GoneDialog onClose={actions.onClose} />
      const { people, admin } = found
      const name = positionLabel(found)
      return (
        <SalaryDialog
          key={admin.updatedAt}
          {...actions}
          name={name}
          people={people}
          current={admin}
          onDelete={() => onOpen({ kind: 'delete', entity: 'positions', id: admin.id, name })}
        />
      )
    }
    case 'delete':
      return (
        <DeleteDialog
          entity={dialog.entity}
          id={dialog.id}
          name={dialog.name}
          onSaved={actions.onSaved}
          onClose={actions.onClose}
        />
      )
  }
}

/** Outra pessoa excluiu o item enquanto a janela estava aberta. */
function GoneDialog({ onClose }: { onClose: () => void }) {
  return (
    <DialogFrame title="Este item não existe mais" onClose={onClose}>
      <p>Outra pessoa o excluiu. Nada do que você digitou foi salvo.</p>
      <div className="actions">
        <Button onClick={onClose}>Fechar</Button>
      </div>
    </DialogFrame>
  )
}
