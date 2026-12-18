import { useReviewThreadActions } from '@/review/thread/input/use-review-thread-actions'
import { useReviewThreads } from '@/review/thread/feed/use-review-threads'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { ConversationThreadCard } from './conversation-thread-card'
import { ReviewGeneralComposer } from '@/review/thread/composer/review-general-composer'
import type { ThreadActions } from '@/review/thread/input/thread-actions'

interface ReviewConversationViewProps {
  wsId: string
  onJumpToLine(thread: ReviewThread): void
}

interface ThreadEntryProps {
  wsId: string
  thread: ReviewThread
  actions: ThreadActions
  onJumpToLine(thread: ReviewThread): void
}

interface ThreadListProps extends Omit<ThreadEntryProps, 'thread'> {
  threads: readonly ReviewThread[]
}

function ThreadEntry({ wsId, thread, actions, onJumpToLine }: ThreadEntryProps) {
  const { error } = actions
  return (
    <div className="rv-thread-entry">
      <ConversationThreadCard
        thread={thread}
        wsId={wsId}
        actions={actions}
        onJumpToLine={onJumpToLine}
      />
      {error?.threadId === thread.id && <p className="rv-error">{error.msg}</p>}
    </div>
  )
}

function ThreadList({ wsId, threads, actions, onJumpToLine }: ThreadListProps) {
  return (
    <section aria-label="Threads" className="rv-thread-list">
      {threads.map((thread) => (
        <ThreadEntry
          key={thread.id}
          wsId={wsId}
          thread={thread}
          actions={actions}
          onJumpToLine={onJumpToLine}
        />
      ))}
    </section>
  )
}

export function ReviewConversationView({ wsId, onJumpToLine }: ReviewConversationViewProps) {
  const threads = useReviewThreads(wsId)
  const actions = useReviewThreadActions(wsId)
  const { error } = actions
  const generalError = error && error.threadId === undefined ? error.msg : null

  return (
    <div className="rv-conversation">
      {threads.length > 0 && (
        <ThreadList wsId={wsId} threads={threads} actions={actions} onJumpToLine={onJumpToLine} />
      )}
      <ReviewGeneralComposer postThread={actions.postThread} error={generalError} />
    </div>
  )
}
