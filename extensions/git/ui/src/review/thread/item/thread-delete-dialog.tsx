import type { PendingDelete } from './pending-delete'
import { ConfirmDialog } from '@/review/control/overlay/confirm-dialog'

interface ThreadDeleteDialogProps {
  target: PendingDelete
  replyCount: number
  onConfirm(): void
  onCancel(): void
}

function descriptionOf({ isRoot }: PendingDelete, replyCount: number): string {
  if (!isRoot) return 'This permanently deletes this reply.'
  if (replyCount > 0) return 'This permanently deletes the whole thread, including all replies.'
  return 'This permanently deletes the comment and its thread.'
}

export function ThreadDeleteDialog({
  target,
  replyCount,
  onConfirm,
  onCancel,
}: ThreadDeleteDialogProps) {
  return (
    <ConfirmDialog
      title={target.isRoot ? 'Delete this thread?' : 'Delete this comment?'}
      description={descriptionOf(target, replyCount)}
      confirmLabel="Delete"
      onConfirm={onConfirm}
      onCancel={onCancel}
    />
  )
}
