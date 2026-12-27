import { Button } from '@/review/control/button'
import type { PatchState } from '@/review/window/plan/patch-state'

interface PatchStateNoticeProps {
  state: PatchState | undefined
  onRetry(): void
}

export function PatchStateNotice({ state, onRetry }: PatchStateNoticeProps) {
  if (state === undefined) return null
  if (state === 'loading') return <span className="rv-muted">Loading…</span>
  return (
    <span className="rv-muted rv-inline-row rv-shrinks">
      <span className="rv-clips">Could not load this diff</span>
      <Button variant="ghost" size="xs" pill onClick={onRetry}>
        Retry
      </Button>
    </span>
  )
}
