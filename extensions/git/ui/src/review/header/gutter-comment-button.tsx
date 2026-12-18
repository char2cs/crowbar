import type { GetHoveredLineResult, SelectedLineRange } from '@pierre/diffs'
import { Plus } from '@phosphor-icons/react'
import { Button } from '@/review/control/basic/button'

interface GutterCommentButtonProps {
  path: string
  getHoveredLine(): unknown
  onStart(path: string, range: SelectedLineRange): void
}

function isHoveredLine(value: unknown): value is GetHoveredLineResult<'diff'> {
  return typeof value === 'object' && value !== null && 'side' in value
}

export function GutterCommentButton({ path, getHoveredLine, onStart }: GutterCommentButtonProps) {
  const start = () => {
    const hovered = getHoveredLine()
    if (!isHoveredLine(hovered)) return
    onStart(path, { start: hovered.lineNumber, end: hovered.lineNumber, side: hovered.side })
  }
  return (
    <Button
      size="icon-sm"
      className="rv-gutter-button"
      aria-label={`Comment on a line in ${path}`}
      onClick={start}
    >
      <Plus />
    </Button>
  )
}
