import { useState } from 'react'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { ThreadActions } from '@/review/thread/input/thread-actions'
import { ConversationThreadHeader } from './conversation-thread-header'
import { isGeneralThread } from '@/review/annotation/thread-annotation'
import { ReviewThreadItem } from '@/review/thread/item/review-thread-item'
import { ReviewThreadSnippet } from './review-thread-snippet'

interface ConversationThreadCardProps {
  thread: ReviewThread
  wsId: string
  actions: ThreadActions
  onJumpToLine(thread: ReviewThread): void
}

export function ConversationThreadCard({
  thread,
  wsId,
  actions,
  onJumpToLine,
}: ConversationThreadCardProps) {
  const [toggled, setToggled] = useState<boolean | null>(null)
  const open = toggled ?? !thread.isResolved
  const header = (
    <ConversationThreadHeader
      thread={thread}
      open={open}
      onToggle={() => setToggled(!open)}
      onJumpToLine={onJumpToLine}
    />
  )
  if (!open) return <div className="rv-card rv-dimmed rv-collapsed-thread">{header}</div>

  return (
    <ReviewThreadItem
      thread={thread}
      currentIdentity={actions.identity}
      header={
        <>
          {header}
          {!isGeneralThread(thread) && <ReviewThreadSnippet wsId={wsId} thread={thread} />}
        </>
      }
      onReply={actions.reply}
      onResolve={actions.resolve}
      onReopen={actions.reopen}
      onEditMessage={actions.edit}
      onDeleteMessage={actions.removeMessage}
      onDeleteThread={actions.removeThread}
    />
  )
}
