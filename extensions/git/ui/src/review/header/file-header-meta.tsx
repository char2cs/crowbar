import { FileThreadCount } from './file-thread-count'
import { PatchStateNotice } from '@/review/window/patch-state-notice'
import type { PatchState } from '@/review/window/plan/patch-state'
import type { FileViewedChange } from './file-viewed-change'
import { ViewedToggle } from './viewed-toggle'

interface FileHeaderMetaProps {
  path: string
  viewed: boolean
  threadCount: number
  state: PatchState | undefined
  onToggleViewed(change: FileViewedChange): void
  onRevealThread(path: string): void
  onExpand(path: string): void
  onRetry(path: string): void
}

export function FileHeaderMeta({
  path,
  viewed,
  threadCount,
  state,
  onToggleViewed,
  onRevealThread,
  onExpand,
  onRetry,
}: FileHeaderMetaProps) {
  return (
    <span className="rv-inline-row rv-shrinks">
      <ViewedToggle path={path} viewed={viewed} onToggle={onToggleViewed} />
      <FileThreadCount path={path} count={threadCount} onReveal={onRevealThread} />
      <PatchStateNotice path={path} state={state} onExpand={onExpand} onRetry={onRetry} />
    </span>
  )
}
