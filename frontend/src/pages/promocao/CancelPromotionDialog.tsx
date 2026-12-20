import { useState } from 'react'
import { Field } from '../../components/Field'
import { FormDialog } from '../../components/FormDialog'
import { api, ApiError, messageOf } from '../../lib/api'
import { longDate, positionLabel, type CareerStep } from '../../lib/employees'
import { isBlank, maxReason } from '../../lib/promotion'

type CancelPromotionDialogProps = {
  name: string
  promotionId: number
  step: CareerStep
  previous: CareerStep | undefined
  onCancelled: () => void
  onClose: () => void
}

/** Anula a última promoção registrada por engano. O registro fica guardado, ao lado da anulação. */
export function CancelPromotionDialog(props: CancelPromotionDialogProps) {
  const { name, promotionId, step, previous, onCancelled, onClose } = props
  const [reason, setReason] = useState('')
  const [errors, setErrors] = useState<{ reason?: string }>({})
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  async function submit() {
    setError('')
    if (isBlank(reason)) return setErrors({ reason: 'Diga por que a promoção está sendo anulada.' })
    if ([...reason.trim()].length > maxReason) return setErrors({ reason: 'Use até 1.000 caracteres.' })
    setErrors({})
    setPending(true)
    try {
      await api(`/promotions/${promotionId}/cancel`, { method: 'POST', body: { reason } })
      onCancelled()
    } catch (cause) {
      if (cause instanceof ApiError && cause.code === 'invalid_reason') setErrors({ reason: cause.message })
      else setError(messageOf(cause))
    } finally {
      setPending(false)
    }
  }

  return (
    <FormDialog
      title="Anular promoção?"
      submitLabel="Anular promoção"
      pending={pending}
      errors={errors}
      error={error}
      onSubmit={() => void submit()}
      onClose={onClose}
    >
      <p>
        {name} volta a {previous ? positionLabel(previous) : 'o cargo anterior'}, e a promoção para{' '}
        {positionLabel(step)}, de {longDate(step.since)}, sai da trajetória. A mudança aparece na hora em Meu espaço.
      </p>
      <p>O registro não é apagado: fica guardado junto com o motivo.</p>
      <Field label="Motivo da anulação" error={errors.reason}>
        {(control) => (
          <textarea
            {...control}
            placeholder="Ex.: cargo escolhido por engano"
            value={reason}
            onChange={(event) => setReason(event.target.value)}
          />
        )}
      </Field>
    </FormDialog>
  )
}
