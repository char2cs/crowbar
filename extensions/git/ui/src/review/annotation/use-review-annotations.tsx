import { useCallback, useMemo } from 'react'
import { useReviewThreadActions } from '@/review/thread/action/use-review-thread-actions'
import { useReviewThreads } from '@/review/thread/feed/use-review-threads'
import { AnnotationView } from './annotation-view'
import { GutterCommentButton } from '@/review/header/gutter-comment-button'
import type { ReviewAnnotation } from './review-annotation'
import type { ReviewAnnotationLayer } from './review-annotation-layer'
import { useAnnotationGroups } from './use-annotation-groups'
import { useThreadDraft } from '@/review/thread/composer/use-thread-draft'

export function useReviewAnnotations({ wsId }: { wsId: string }): ReviewAnnotationLayer {
  const threads = useReviewThreads(wsId)
  const thread = useReviewThreadActions(wsId)
  const { identity, clearError, postThread } = thread
  const { reply, resolve, reopen, edit, removeMessage, removeThread } = thread
  const { draft, startDraft, cancelDraft, submitDraft, onSelectedLinesChange } = useThreadDraft(
    postThread,
    clearError,
  )
  const groups = useAnnotationGroups(threads, draft)

  const actions = useMemo(
    () => ({ reply, resolve, reopen, edit, removeMessage, removeThread }),
    [reply, resolve, reopen, edit, removeMessage, removeThread],
  )

  const renderAnnotation = useCallback(
    (annotation: ReviewAnnotation) => (
      <AnnotationView
        annotation={annotation}
        identity={identity}
        actions={actions}
        onSubmitDraft={(body) => void submitDraft(body)}
        onCancelDraft={cancelDraft}
      />
    ),
    [identity, actions, submitDraft, cancelDraft],
  )

  const renderGutterUtility = useCallback<ReviewAnnotationLayer['renderGutterUtility']>(
    (getHoveredLine, item) => (
      <GutterCommentButton path={item.id} getHoveredLine={getHoveredLine} onStart={startDraft} />
    ),
    [startDraft],
  )

  return { ...groups, onSelectedLinesChange, renderAnnotation, renderGutterUtility }
}
