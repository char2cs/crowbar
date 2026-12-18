import { DotsThree } from '@phosphor-icons/react'
import { useState } from 'react'
import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewMessage } from '@/review/thread/model/review-message'
import type { AuthorDisplay } from './author-display'
import { CommentComposer } from '@/review/thread/composer/comment-composer'
import { ActionMenu } from '@/review/control/overlay/action-menu'
import { Avatar } from '@/review/control/basic/avatar'
import { Badge } from '@/review/control/basic/badge'
import { formatRelativeDate } from './format-relative-date'
import { MarkdownBody } from '@/review/markdown/markdown-body'
import { messageMenuItems } from './message-menu-items'
import { resolveAuthorDisplay } from './resolve-author-display'

interface ReviewMessageRowProps {
  message: ReviewMessage
  currentIdentity: IdentityDto | null | undefined
  canEdit: boolean
  canDelete: boolean
  isEditing: boolean
  onStartEdit(): void
  onRequestDelete(): void
  onSubmitEdit(body: string): void
  onCancelEdit(): void
}

const MUTED = 'rv-muted'

const COPIED = 'Copied to clipboard'

const COPY_FAILED = 'Could not copy to clipboard'

async function copyOutcome(body: string): Promise<string> {
  try {
    await navigator.clipboard.writeText(body)
    return COPIED
  } catch {
    return COPY_FAILED
  }
}

interface MessageHeadProps {
  display: AuthorDisplay
  createdAt: string
  note: string | null
  menu: ReturnType<typeof messageMenuItems> | null
}

function MessageHead({ display, createdAt, note, menu }: MessageHeadProps) {
  return (
    <div className="rv-message-head">
      <span className="rv-author">{display.name}</span>
      {display.login && <span className={MUTED}>@{display.login}</span>}
      {display.isAgent && <Badge variant="agent">agent</Badge>}
      <span className={MUTED}>· {formatRelativeDate(createdAt)}</span>
      {note && (
        <span role="status" className={MUTED}>
          {note}
        </span>
      )}
      {menu && (
        <ActionMenu label="Comment actions" icon={<DotsThree weight="bold" />} items={menu} />
      )}
    </div>
  )
}

export function ReviewMessageRow({
  message,
  currentIdentity,
  canEdit,
  canDelete,
  isEditing,
  onStartEdit,
  onRequestDelete,
  onSubmitEdit,
  onCancelEdit,
}: ReviewMessageRowProps) {
  const [copyNote, setCopyNote] = useState<string | null>(null)
  const display = resolveAuthorDisplay(message, currentIdentity)
  const items = messageMenuItems({
    canEdit,
    canDelete,
    onEdit: onStartEdit,
    onCopy: () => void copyOutcome(message.body).then(setCopyNote),
    onDelete: onRequestDelete,
  })
  const menu = !isEditing && (canEdit || canDelete) ? items : null
  const body = isEditing ? (
    <CommentComposer
      initialValue={message.body}
      submitLabel="Save"
      onSubmit={onSubmitEdit}
      onCancel={onCancelEdit}
    />
  ) : (
    <MarkdownBody source={message.body} />
  )

  return (
    <div className="rv-message">
      <Avatar name={display.name} src={display.avatarUrl} />
      <div className="rv-message-main">
        <MessageHead display={display} createdAt={message.createdAt} note={copyNote} menu={menu} />
        {body}
      </div>
    </div>
  )
}
