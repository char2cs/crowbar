import { CheckBox } from '@/review/control/check-box'
import type { FileViewedChange } from './file-viewed-change'

interface ViewedToggleProps {
  path: string
  viewed: boolean
  onToggle(change: FileViewedChange): void
}

export function ViewedToggle({ path, viewed, onToggle }: ViewedToggleProps) {
  return (
    <label className="rv-viewed-toggle">
      <CheckBox
        checked={viewed}
        onChange={(event) => onToggle({ path, viewed: event.target.checked })}
      />
      Viewed
    </label>
  )
}
