import { levelLabel, type Level } from '../lib/level'

export function LevelBadge({ level }: { level: Level }) {
  return <span className="lv">{levelLabel(level)}</span>
}
