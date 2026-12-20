import { useState } from 'react'
import { Field } from '../../components/Field'
import { FormDialog } from '../../components/FormDialog'
import { api } from '../../lib/api'
import { levelLabel, levels, type Level } from '../../lib/level'
import { parseMoney } from '../../lib/organization'
import { useSave, type DialogProps } from './useSave'

type PositionDialogProps = Pick<DialogProps, 'onClose'> & {
  /** Preenchidos quando a pessoa escolhe um nível que falta em um cargo. */
  title?: string
  level?: Level
  onSaved: (notice: string, title: string) => void
}

export function PositionDialog({ title: fixedTitle, level: startLevel, onSaved, onClose }: PositionDialogProps) {
  const [title, setTitle] = useState(fixedTitle ?? '')
  const [level, setLevel] = useState<Level>(startLevel ?? 'junior')
  const [salary, setSalary] = useState('')
  const { pending, errors, error, check, save } = useSave()

  async function submit() {
    const baseSalaryCents = parseMoney(salary)
    const isValid = check({
      ...(!title.trim() && { name: 'Informe o cargo.' }),
      ...(!baseSalaryCents && { salary: 'Informe um valor como 5.200,00.' }),
    })
    if (!isValid) return
    const saved = await save(() => api('/positions', { method: 'POST', body: { title, level, baseSalaryCents } }))
    if (saved) onSaved(fixedTitle ? 'Nível criado.' : 'Cargo criado.', title)
  }

  return (
    <FormDialog
      title={fixedTitle ? `Novo nível de ${fixedTitle}` : 'Novo cargo'}
      submitLabel={fixedTitle ? 'Criar nível' : 'Criar cargo'}
      pending={pending}
      errors={errors}
      error={error}
      onSubmit={() => void submit()}
      onClose={onClose}
    >
      <p>O cargo e o nível não mudam depois. Se houver erro, dá para excluir enquanto ninguém os tiver usado.</p>
      {!fixedTitle && (
        <Field label="Cargo" help="Sem o nível, por exemplo: Desenvolvedor." error={errors.name}>
          {(control) => (
            <input
              {...control}
              type="text"
              autoComplete="off"
              value={title}
              onChange={(event) => setTitle(event.target.value)}
            />
          )}
        </Field>
      )}
      <Field label="Nível" error={errors.level}>
        {(control) => (
          <select {...control} value={level} onChange={(event) => setLevel(event.target.value as Level)}>
            {levels.map((item) => (
              <option key={item} value={item}>
                {levelLabel(item)}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field label="Remuneração base (R$)" error={errors.salary}>
        {(control) => (
          <input
            {...control}
            type="text"
            inputMode="decimal"
            autoComplete="off"
            placeholder="5.200,00"
            value={salary}
            onChange={(event) => setSalary(event.target.value)}
          />
        )}
      </Field>
    </FormDialog>
  )
}
