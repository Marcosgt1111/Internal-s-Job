import { useState } from 'react'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { Field } from '../../components/Field'
import { FormDialog } from '../../components/FormDialog'
import { api } from '../../lib/api'
import { formatMoney, peopleCount } from '../../lib/employees'
import { moneyField, parseMoney, variationText, type PositionLevel } from '../../lib/organization'
import { useSave, type DialogProps } from './useSave'

type SalaryDialogProps = DialogProps & {
  /** Cargo e nível, por exemplo "Desenvolvedor Pleno". */
  name: string
  people: number
  current: NonNullable<PositionLevel['admin']>
  onDelete: () => void
}

/** Novo valor e, depois, a confirmação com o efeito: não há histórico para desfazer. */
export function SalaryDialog({ name, people, current, onDelete, onSaved, onReload, onClose }: SalaryDialogProps) {
  const [salary, setSalary] = useState(() => moneyField(current.baseSalaryCents))
  const [isConfirming, setIsConfirming] = useState(false)
  const { pending, errors, error, isStale, check, save } = useSave()
  const cents = parseMoney(salary)

  function review() {
    if (!cents) check({ salary: 'Informe um valor como 5.200,00.' })
    else if (cents === current.baseSalaryCents) check({ salary: 'Este já é o valor atual.' })
    else if (check({})) setIsConfirming(true)
  }

  async function confirm() {
    const body = { baseSalaryCents: cents, updatedAt: current.updatedAt }
    const saved = await save(() => api(`/positions/${current.id}/salary`, { method: 'PUT', body }))
    if (saved) onSaved(`Remuneração de ${name} atualizada.`)
    else setIsConfirming(false) // o erro aparece no formulário, com o valor digitado
  }

  if (isConfirming && cents) {
    return (
      <ConfirmDialog
        key="confirm"
        title={`Alterar a remuneração de ${name}?`}
        confirmLabel="Alterar remuneração"
        pending={pending}
        error=""
        onConfirm={() => void confirm()}
        onClose={() => setIsConfirming(false)}
      >
        <dl className="facts">
          <div>
            <dt>Valor atual</dt>
            <dd>{formatMoney(current.baseSalaryCents)}</dd>
          </div>
          <div>
            <dt>Valor novo</dt>
            <dd>
              {formatMoney(cents)} <span className="small muted">{variationText(current.baseSalaryCents, cents)}</span>
            </dd>
          </div>
          <div>
            <dt>Quem é afetado</dt>
            <dd>{people === 0 ? 'Ninguém com conta ativa' : `${peopleCount(people)} com conta ativa`}</dd>
          </div>
        </dl>
        <p>
          A mudança vale na hora e aparece no Meu espaço de cada pessoa do cargo.{' '}
          <strong>O valor anterior não fica guardado.</strong>
        </p>
      </ConfirmDialog>
    )
  }

  return (
    <FormDialog
      key="form"
      title={`Remuneração de ${name}`}
      submitLabel="Continuar"
      pending={pending}
      errors={errors}
      error={error}
      onReload={isStale ? onReload : undefined}
      onDelete={onDelete}
      deleteLabel="Excluir nível"
      onSubmit={review}
      onClose={onClose}
    >
      <Field
        label="Remuneração base (R$)"
        help={`Valor atual: ${formatMoney(current.baseSalaryCents)}.`}
        error={errors.salary}
      >
        {(control) => (
          <input
            {...control}
            type="text"
            inputMode="decimal"
            autoComplete="off"
            value={salary}
            onChange={(event) => setSalary(event.target.value)}
          />
        )}
      </Field>
    </FormDialog>
  )
}
