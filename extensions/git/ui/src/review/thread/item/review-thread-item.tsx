import type { ReactNode } from 'react'
import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { classNames } from '@/review/control/basic/class-names'
import { ThreadDeleteDialog } from './thread-delete-dialog'
import { ThreadFooter } from './thread-footer'
import { ThreadMessages } from './thread-messages'
import { useThreadItemState } from './use-thread-item-state'

interface ReviewThreadItemProps {
  thread: ReviewThread
  currentIdentity?: IdentityDto | null
  header?: ReactNode
  onReply(threadId: string, body: string): Promise<unknown>
  onResolve(threadId: string): Promise<unknown>
  onReopen(threadId: string): Promise<unknown>
  onEditMessage?(threadId: string, messageId: string, body: string): Promise<unknown>
  onDeleteMessage?(threadId: string, messageId: string): Promise<unknown>
  onDeleteThread?(threadId: string): Promise<unknown>
}

function threadClassName(thread: ReviewThread, header: ReactNode): string {
  return classNames(
    'rv-thread',
    Boolean(header) && 'rv-thread-carded',
    thread.isResolved && 'rv-dimmed',
  )
}

export function ReviewThreadItem(props: ReviewThreadItemProps) {
  const { thread, currentIdentity, header, onReply, onResolve, onReopen } = props
  const state = useThreadItemState({ threadId: thread.id, ...props })
  const { pendingDelete } = state

  return (
    <div className={threadClassName(thread, header)}>
      {header}
      <ThreadMessages
        thread={thread}
        currentIdentity={currentIdentity}
        editingId={state.editingId}
        canEditMessages={Boolean(props.onEditMessage)}
        canDeleteMessages={Boolean(props.onDeleteMessage)}
        canDeleteThread={Boolean(props.onDeleteThread)}
        onStartEdit={state.setEditingId}
        onRequestDelete={state.setPendingDelete}
        onSubmitEdit={(messageId, body) => void state.submitEdit(messageId, body)}
        onCancelEdit={() => state.setEditingId(null)}
      />
      <ThreadFooter
        isResolved={thread.isResolved}
        hasHeader={Boolean(header)}
        onReply={(body) => onReply(thread.id, body)}
        onResolve={() => onResolve(thread.id)}
        onReopen={() => onReopen(thread.id)}
      />
      {pendingDelete && (
        <ThreadDeleteDialog
          target={pendingDelete}
          replyCount={thread.messages.length - 1}
          onConfirm={() => void state.confirmDelete()}
          onCancel={() => state.setPendingDelete(null)}
        />
      )}
    </div>
  )
}
