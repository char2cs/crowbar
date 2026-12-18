import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewMessage } from '@/review/thread/model/review-message'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { PendingDelete } from './pending-delete'
import { ReviewMessageRow } from '@/review/thread/message/review-message-row'

interface ThreadMessagesProps {
  thread: ReviewThread
  currentIdentity: IdentityDto | null | undefined
  editingId: string | null
  canEditMessages: boolean
  canDeleteMessages: boolean
  canDeleteThread: boolean
  onStartEdit(messageId: string): void
  onRequestDelete(target: PendingDelete): void
  onSubmitEdit(messageId: string, body: string): void
  onCancelEdit(): void
}

function ownsMessage(message: ReviewMessage, login: string | undefined): boolean {
  return !message.isAgent && Boolean(login) && message.author === login
}

export function ThreadMessages(props: ThreadMessagesProps) {
  const { thread, currentIdentity, editingId, onStartEdit, onRequestDelete } = props
  return (
    <div className="rv-thread-messages">
      {thread.messages.map((message, index) => (
        <ReviewMessageRow
          key={message.id}
          message={message}
          currentIdentity={currentIdentity}
          canEdit={props.canEditMessages && ownsMessage(message, currentIdentity?.login)}
          canDelete={index === 0 ? props.canDeleteThread : props.canDeleteMessages}
          isEditing={editingId === message.id}
          onStartEdit={() => onStartEdit(message.id)}
          onRequestDelete={() => onRequestDelete({ messageId: message.id, isRoot: index === 0 })}
          onSubmitEdit={(body) => props.onSubmitEdit(message.id, body)}
          onCancelEdit={props.onCancelEdit}
        />
      ))}
    </div>
  )
}
