import { CaretDown, CaretRight } from '@phosphor-icons/react'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { Badge } from '@/review/control/basic/badge'
import { isGeneralThread } from '@/review/annotation/thread-annotation'

interface ConversationThreadHeaderProps {
  thread: ReviewThread
  open: boolean
  onToggle(): void
  onJumpToLine(thread: ReviewThread): void
}

export function ConversationThreadHeader({
  thread,
  open,
  onToggle,
  onJumpToLine,
}: ConversationThreadHeaderProps) {
  const general = isGeneralThread(thread)
  const Chevron = open ? CaretDown : CaretRight
  return (
    <header className="rv-thread-header">
      <button
        type="button"
        aria-expanded={open}
        aria-label={open ? 'Collapse thread' : 'Expand thread'}
        className="rv-icon-button"
        onClick={onToggle}
      >
        <Chevron aria-hidden />
      </button>
      {general ? (
        <span className="rv-muted">General comment</span>
      ) : (
        <span className="rv-mono rv-truncate">
          {thread.filePath}:{thread.lineNumber}
        </span>
      )}
      {thread.isResolved && <Badge>Resolved</Badge>}
      {!general && (
        <button type="button" className="rv-link-button" onClick={() => onJumpToLine(thread)}>
          Jump to line
        </button>
      )}
    </header>
  )
}
