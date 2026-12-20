import { useState } from 'react'
import { Field } from '../../components/Field'
import { FormDialog } from '../../components/FormDialog'
import { api } from '../../lib/api'
import type { Department } from '../../lib/organization'
import { useSave, type DialogProps } from './useSave'

type DepartmentDialogProps = DialogProps & {
  /** Sem departamento, cria um novo. */
  department?: Department
  onDelete?: () => void
}

export function DepartmentDialog({ department, onDelete, onSaved, onReload, onClose }: DepartmentDialogProps) {
  const [name, setName] = useState(department?.name ?? '')
  const { pending, errors, error, isStale, check, save } = useSave()

  async function submit() {
    if (!check(name.trim() ? {} : { name: 'Informe o nome.' })) return
    const saved = await save(() =>
      department
        ? api(`/departments/${department.id}`, { method: 'PUT', body: { name, updatedAt: department.updatedAt } })
        : api('/departments', { method: 'POST', body: { name } }),
    )
    if (saved) onSaved(department ? 'Departamento atualizado.' : 'Departamento criado.')
  }

  return (
    <FormDialog
      title={department ? 'Editar departamento' : 'Novo departamento'}
      submitLabel={department ? 'Salvar' : 'Criar departamento'}
      pending={pending}
      errors={errors}
      error={error}
      onReload={isStale ? onReload : undefined}
      onDelete={onDelete}
      deleteLabel="Excluir departamento"
      onSubmit={() => void submit()}
      onClose={onClose}
    >
      <Field label="Nome do departamento" error={errors.name}>
        {(control) => (
          <input
            {...control}
            type="text"
            autoComplete="off"
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
        )}
      </Field>
    </FormDialog>
  )
}
