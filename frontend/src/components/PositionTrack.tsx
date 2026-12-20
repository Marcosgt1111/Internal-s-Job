import { formatMoney, peopleCount } from '../lib/employees'
import { levelLabel, type Level } from '../lib/level'
import { trackOf, type Position, type PositionLevel } from '../lib/organization'
import { Button } from './Button'

type PositionTrackProps = {
  position: Position
  /** Só para administradores: sem elas, a trilha é de leitura. */
  onAdd?: (level: Level) => void
  onEdit?: (level: PositionLevel) => void
}

/** Os quatro níveis de um cargo, com quantas pessoas há em cada um. */
export function PositionTrack({ position, onAdd, onEdit }: PositionTrackProps) {
  return (
    <ol className="track">
      {trackOf(position).map(({ level, found }, index) => (
        <li key={level} className={found ? 'step' : 'step other'}>
          <span className="n">Nível {index + 1}</span>
          <b>{levelLabel(level)}</b>
          <small>{found ? peopleCount(found.people) : 'Não cadastrado'}</small>
          {found?.admin && <div className="money">{formatMoney(found.admin.baseSalaryCents)}</div>}
          {found && onEdit && (
            <Button
              variant="ghost"
              size="sm"
              aria-label={`Alterar remuneração de ${position.title} ${levelLabel(level)}`}
              onClick={() => onEdit(found)}
            >
              Alterar
            </Button>
          )}
          {!found && onAdd && (
            <Button
              variant="ghost"
              size="sm"
              aria-label={`Adicionar ${position.title} ${levelLabel(level)}`}
              onClick={() => onAdd(level)}
            >
              Adicionar
            </Button>
          )}
        </li>
      ))}
    </ol>
  )
}
