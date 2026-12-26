import { CheckBox } from '@/review/control/check-box'
import { rowMarks, rowPath, viewedPose } from './viewed-selection'
import type { ChangeRow } from '@/changes/tree/node/change-row'
import type { ViewedToggle } from './viewed-toggle'

interface ViewedBoxProps {
  row: ChangeRow
  toggle: ViewedToggle
}

export function ViewedBox({ row, toggle }: ViewedBoxProps) {
  const { checked, mixed } = viewedPose(row)
  return (
    <CheckBox
      aria-label={`Viewed ${rowPath(row)}`}
      checked={checked}
      mixed={mixed}
      onChange={(event) =>
        event.target.checked ? toggle.mark(rowMarks(row)) : toggle.unmark(rowMarks(row))
      }
    />
  )
}
