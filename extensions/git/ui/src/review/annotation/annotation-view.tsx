import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { CommentComposer } from '@/review/thread/composer/comment-composer'
import { ReviewThreadItem } from '@/review/thread/item/review-thread-item'
import type { ThreadActions } from '@/review/thread/input/thread-actions'
import type { ReviewAnnotation } from './review-annotation'
import { isDraftThread } from '@/review/thread/composer/use-thread-draft'

interface AnnotationViewProps {
  annotation: ReviewAnnotation
  identity: IdentityDto | null
  actions: Pick<
    ThreadActions,
    'reply' | 'resolve' | 'reopen' | 'edit' | 'removeMessage' | 'removeThread'
  >
  onSubmitDraft(body: string): void
  onCancelDraft(): void
}

function composerTitle(draft: ReviewThread): string {
  const half = draft.side === 'old' ? 'the original' : 'the new'
  if (draft.startLine === draft.endLine) return `Comment on line ${draft.endLine} of ${half} file`
  return `Comment on lines ${draft.startLine}–${draft.endLine} of ${half} file`
}

export function AnnotationView({
  annotation,
  identity,
  actions,
  onSubmitDraft,
  onCancelDraft,
}: AnnotationViewProps) {
  const thread = annotation.metadata
  if (isDraftThread(thread)) {
    return (
      <div className="rv-draft">
        <CommentComposer
          title={composerTitle(thread)}
          submitLabel="Comment"
          onSubmit={onSubmitDraft}
          onCancel={onCancelDraft}
        />
      </div>
    )
  }
  return (
    <ReviewThreadItem
      thread={thread}
      currentIdentity={identity}
      onReply={actions.reply}
      onResolve={actions.resolve}
      onReopen={actions.reopen}
      onEditMessage={actions.edit}
      onDeleteMessage={actions.removeMessage}
      onDeleteThread={actions.removeThread}
    />
  )
}
