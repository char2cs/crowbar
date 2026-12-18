import { Button } from '@/review/control/basic/button'
import type { PatchState } from '@/review/window/plan/patch-state'

interface PatchStateNoticeProps {
  path: string
  state: PatchState | undefined
  onExpand(path: string): void
  onRetry(path: string): void
}

export function PatchStateNotice({ path, state, onExpand, onRetry }: PatchStateNoticeProps) {
  if (state === undefined) return null
  if (state === 'loading') return <span className="rv-muted">Loading…</span>
  if (state === 'failed') {
    return (
      <span className="rv-muted rv-inline-row">
        Could not load this diff
        <Button variant="ghost" size="xs" pill onClick={() => onRetry(path)}>
          Retry
        </Button>
      </span>
    )
  }
  return (
    <span className="rv-muted rv-inline-row">
      Diff truncated
      <Button variant="ghost" size="xs" pill onClick={() => onExpand(path)}>
        Show all
      </Button>
    </span>
  )
}
