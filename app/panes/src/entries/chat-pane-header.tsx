import { useState } from 'react'
import { CodeIcon, GitPullRequestIcon } from '@phosphor-icons/react'
import { formatChangeCount } from '@/components/layout/format-change-count'
import { InlineRenameInput } from '@/components/sidebar/inline-rename-input'
import { performRenameChat } from '@/components/sidebar/lib/row-actions'
import { Button } from '@/components/ui/button'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat-title-text'
import { ChatHeaderSlot } from '@/features/agent/hooks/chat-header-slot'
import { WorkspaceRoute } from '@/features/tabs/components/workspace-route'
import {
  useChatBranchHeaderModel,
  type ChatHeaderRoute,
} from '@/features/tabs/hooks/use-chat-branch-header-model'
import { cn } from '@/lib/utils'
import '@/features/agent/styles/chat-header.css'

interface ChatPaneHeaderProps {
  chatId: string
  wsId: string | null
  onOpenReview?: () => void
  onToggleIde?: () => void
}

export function ChatPaneHeader({ chatId, wsId, onOpenReview, onToggleIde }: ChatPaneHeaderProps) {
  const { title, route } = useChatBranchHeaderModel(chatId, wsId)
  return (
    <header className="chat-header" data-swipe="handle">
      <div className="names">
        <HeaderTitle chatId={chatId} title={title} />
        {route && <HeaderRoute route={route} />}
      </div>
      {route?.kind === 'branch' && onOpenReview && (
        <ReviewChip added={route.added} deleted={route.deleted} onOpen={onOpenReview} />
      )}
      <ChatHeaderSlot />
      {wsId && onToggleIde && (
        <Button
          variant="ghost"
          className="chip"
          aria-label="Open IDE shell"
          tooltip="Open IDE shell"
          tooltipSide="bottom"
          onClick={onToggleIde}
        >
          <CodeIcon className="size-3.5" />
        </Button>
      )}
    </header>
  )
}

function HeaderTitle({ chatId, title }: { chatId: string; title: string | null }) {
  const [renaming, setRenaming] = useState(false)
  const rename = (name: string) => {
    setRenaming(false)
    if (name !== title) void performRenameChat(chatId, name)
  }
  if (!renaming || title === null) {
    return (
      <span className={cn(CHAT_TITLE_TEXT, 'truncate')} onDoubleClick={() => setRenaming(true)}>
        {title}
      </span>
    )
  }
  return (
    <InlineRenameInput
      defaultValue={title}
      className={CHAT_TITLE_TEXT}
      onConfirm={rename}
      onCancel={() => setRenaming(false)}
    />
  )
}

function HeaderRoute({ route }: { route: ChatHeaderRoute }) {
  return (
    <span className="route">
      {route.kind === 'project' ? (
        <span className="truncate">{route.name}</span>
      ) : (
        <WorkspaceRoute
          repoName={route.repoName}
          parentBranch={route.parentBranch}
          branch={route.branch}
        />
      )}
    </span>
  )
}

function ReviewChip({
  added,
  deleted,
  onOpen,
}: {
  added: number
  deleted: number
  onOpen: () => void
}) {
  if (added <= 0 && deleted <= 0) return null
  return (
    <Button
      variant="ghost"
      className="chip review"
      aria-label="Review changes"
      tooltip="Review changes"
      tooltipSide="bottom"
      onClick={onOpen}
    >
      <GitPullRequestIcon className="size-3" />
      {added > 0 && <span className="added">+{formatChangeCount(added)}</span>}
      {deleted > 0 && <span className="deleted">-{formatChangeCount(deleted)}</span>}
    </Button>
  )
}
