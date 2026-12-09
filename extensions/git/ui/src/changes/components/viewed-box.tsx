import { useCallback } from 'react'
import { rowMarks, rowPath, viewedPose } from '../lib/viewed-selection'
import type { ChangeRow } from '../types/change-row'
import type { ViewedToggle } from '../types/viewed-toggle'

interface ViewedBoxProps {
  row: ChangeRow
  toggle: ViewedToggle
}

export function ViewedBox({ row, toggle }: ViewedBoxProps) {
  const { checked, mixed } = viewedPose(row)
  const indeterminate = useCallback(
    (box: HTMLInputElement | null) => {
      if (box) box.indeterminate = mixed
    },
    [mixed],
  )
  return (
    <input
      ref={indeterminate}
      type="checkbox"
      className="ch-viewed"
      aria-label={`Viewed ${rowPath(row)}`}
      checked={checked}
      onChange={(event) =>
        event.target.checked ? toggle.mark(rowMarks(row)) : toggle.unmark(rowMarks(row))
      }
    />
  )
}
