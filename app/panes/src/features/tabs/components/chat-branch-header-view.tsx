import type { ReactNode } from 'react'
import { ChatsCircle, GitBranch } from '@phosphor-icons/react'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat-title-text'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import { ProjectIconMark } from '@/components/layout/project-icon-mark'
import { ROW_GLYPH_BOX, ROW_SUBLABEL } from '@/components/layout/workspace-row-base'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'
import { cn } from '@/lib/utils'

interface ChatBranchHeaderViewProps {
  model: ChatHeaderModel
  titleSlot?: ReactNode
  className?: string
  onDoubleClick?: () => void
}

export function ChatBranchHeaderView({
  model,
  titleSlot,
  className,
  onDoubleClick,
}: ChatBranchHeaderViewProps) {
  const { title, working, isThread, lead, route } = model
  const glyph = (size: string) => (
    <KindGlyph
      working={working}
      isThread={isThread}
      className={size === 'lg' ? 'size-5' : 'size-[13px]'}
      iconClassName={size === 'lg' ? 'size-[18px]' : 'size-[13px]'}
    />
  )

  return (
    <div
      data-testid="chat-branch-header"
      className={cn('flex items-center gap-2 text-[13px]', className)}
      onDoubleClick={onDoubleClick}
    >
      {lead ? (
        <span data-testid="chat-branch-header-project-icon" className="flex shrink-0 items-center">
          <ProjectIconMark project={lead.project} size="xl" />
        </span>
      ) : (
        title !== null && glyph('lg')
      )}

      <span className="flex min-w-0 flex-1 flex-col justify-center">
        {titleSlot ?? <ChatTitle title={title} className="truncate" />}
        {route && (
          <span className={cn(ROW_SUBLABEL, 'flex items-center gap-1')}>
            {glyph('sm')}
            <span data-testid="chat-branch-header-route" className="min-w-0 truncate">
              {route.name}
            </span>
          </span>
        )}
      </span>
    </div>
  )
}

function KindGlyph({
  working,
  isThread,
  className,
  iconClassName,
}: {
  working: boolean
  isThread: boolean
  className: string
  iconClassName: string
}) {
  return (
    <span data-testid="chat-branch-header-glyph" className={cn(ROW_GLYPH_BOX, className)}>
      {working ? (
        <FlickerSpinner className={iconClassName} />
      ) : isThread ? (
        <ChatsCircle
          data-testid="chat-branch-header-chat-icon"
          className={cn(iconClassName, 'text-muted-foreground')}
          weight="regular"
        />
      ) : (
        <GitBranch
          data-testid="chat-branch-header-branch-icon"
          className={cn(iconClassName, 'text-muted-foreground')}
        />
      )}
    </span>
  )
}

function ChatTitle({ title, className }: { title: string | null; className: string }) {
  return (
    <span
      data-testid="chat-branch-header-title"
      data-title-pending={title === null ? 'true' : undefined}
      className={cn(CHAT_TITLE_TEXT, className)}
    >
      {title}
    </span>
  )
}
