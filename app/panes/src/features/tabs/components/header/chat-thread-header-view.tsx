import type { ReactNode } from 'react'
import { ChatsCircle } from '@phosphor-icons/react'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat/chat-title-text'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { ProjectIconMark } from '@/components/layout/project-icon/project-icon-mark'
import { ROW_GLYPH_BOX, ROW_SUBLABEL } from '@/components/sidebar/workspace-row-base'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'
import { cn } from '@/lib/styling/class-names'

interface ChatThreadHeaderViewProps {
  model: ChatHeaderModel
  titleSlot?: ReactNode
  className?: string
  onDoubleClick?: () => void
}

export function ChatThreadHeaderView({
  model,
  titleSlot,
  className,
  onDoubleClick,
}: ChatThreadHeaderViewProps) {
  const { title, working, lead, route, branch } = model
  const place = branch?.name ?? route?.name
  const glyph = (size: string) => (
    <KindGlyph
      working={working}
      className={size === 'lg' ? 'size-5' : 'size-[13px]'}
      iconClassName={size === 'lg' ? 'size-[18px]' : 'size-[13px]'}
    />
  )

  return (
    <div
      data-testid="chat-thread-header"
      className={cn(
        'flex items-center gap-2 text-[length:calc(13px*var(--app-ui-scale))]',
        className,
      )}
      onDoubleClick={onDoubleClick}
    >
      {lead ? (
        <span data-testid="chat-thread-header-project-icon" className="flex shrink-0 items-center">
          <ProjectIconMark project={lead.project} size="xl" />
        </span>
      ) : (
        title !== null && glyph('lg')
      )}

      <span className="flex min-w-0 flex-1 flex-col justify-center">
        {titleSlot ?? <ChatTitle title={title} className="truncate" />}
        {place && (
          <span className={cn(ROW_SUBLABEL, 'flex items-center gap-1')}>
            {glyph('sm')}
            <RouteLine place={place} branch={branch} />
          </span>
        )}
      </span>
    </div>
  )
}

function RouteLine({ place, branch }: { place: string; branch: ChatHeaderModel['branch'] }) {
  return (
    <span data-testid="chat-thread-header-route" className="flex min-w-0 whitespace-pre">
      <span className="truncate">{place}</span>
      {branch?.added && <span className="text-git-added"> {branch.added}</span>}
      {branch?.deleted && <span className="text-git-deleted"> {branch.deleted}</span>}
    </span>
  )
}

function KindGlyph({
  working,
  className,
  iconClassName,
}: {
  working: boolean
  className: string
  iconClassName: string
}) {
  return (
    <span data-testid="chat-thread-header-glyph" className={cn(ROW_GLYPH_BOX, className)}>
      {working ? (
        <FlickerSpinner className={iconClassName} />
      ) : (
        <ChatsCircle
          data-testid="chat-thread-header-chat-icon"
          className={cn(iconClassName, 'text-muted-foreground')}
          weight="regular"
        />
      )}
    </span>
  )
}

function ChatTitle({ title, className }: { title: string | null; className: string }) {
  return (
    <span
      data-testid="chat-thread-header-title"
      data-title-pending={title === null ? 'true' : undefined}
      className={cn(CHAT_TITLE_TEXT, className)}
    >
      {title}
    </span>
  )
}
