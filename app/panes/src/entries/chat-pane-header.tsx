import { useState } from 'react'
import { CodeIcon, GitPullRequestIcon } from '@phosphor-icons/react'
import { formatChangeCount } from '@/components/layout/format-change-count'
import { WorkspaceBranchIcon } from '@/components/layout/workspace-branch-icon'
import { InlineRenameInput } from '@/components/sidebar/inline-rename-input'
import { performRenameChat } from '@/components/sidebar/lib/row-actions'
import { Button } from '@/components/ui/button'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat-title-text'
import type { WorkspaceStatus } from '@/core/entities/repo-types'
import { selectWorkspace, useSelect } from '@/core/entities/select'
import { ChatHeaderSlot } from '@/features/agent/hooks/chat-header-slot'
import { WorkspaceRoute } from '@/features/tabs/components/workspace-route'
import {
  useChatBranchHeaderModel,
  type ChatHeaderRoute,
} from '@/features/tabs/hooks/use-chat-branch-header-model'
import { cn } from '@/lib/utils'
import '@/features/agent/styles/chat-header.css'
import { moveFromBareGround, useWindowRoom, WindowClose, type WindowControls } from './window-grip'

interface ChatPaneHeaderProps {
  chatId: string
  wsId: string | null
  onOpenReview?: () => void
  onToggleIde?: () => void
  controls?: WindowControls
}

const PADDING_LEFT = 12

export function ChatPaneHeader({
  chatId,
  wsId,
  onOpenReview,
  onToggleIde,
  controls,
}: ChatPaneHeaderProps) {
  const { title, route } = useChatBranchHeaderModel(chatId, wsId)
  const status = useSelect((s) => (wsId ? selectWorkspace(s, wsId)?.status : undefined))
  const room = useWindowRoom()
  const held = controls && room.height > 0 ? controls : undefined
  const style = held && { height: room.height, paddingLeft: Math.max(PADDING_LEFT, room.inset) }
  return (
    // react-doctor-disable-next-line no-static-element-interactions -- the bare header is the window's title bar, a pointer-only drag region; the window moves by keyboard through the system
    <header
      className="chat-header"
      data-swipe="handle"
      style={style}
      onMouseDown={held && ((event) => moveFromBareGround(event, held))}
    >
      {held && room.close && <WindowClose controls={held} />}
      <div className="names">
        <HeaderTitle chatId={chatId} title={title} />
        {route && <HeaderRoute route={route} />}
      </div>
      {route?.kind === 'branch' && onOpenReview && (
        <ReviewChip
          status={status}
          added={route.added}
          deleted={route.deleted}
          onOpen={onOpenReview}
        />
      )}
      <ChatHeaderSlot />
      {wsId && onToggleIde && (
        <Button
          variant="outline"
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
  status,
  added,
  deleted,
  onOpen,
}: {
  status?: WorkspaceStatus
  added: number
  deleted: number
  onOpen: () => void
}) {
  const pullRequest = status?.startsWith('pr-') ? status : undefined
  const unchanged = added <= 0 && deleted <= 0
  if (unchanged && !pullRequest) return null
  return (
    <Button
      variant="outline"
      className="chip review"
      aria-label="Review changes"
      tooltip="Review changes"
      tooltipSide="bottom"
      onClick={onOpen}
    >
      {pullRequest ? (
        <WorkspaceBranchIcon status={pullRequest} size="size-3" />
      ) : (
        <GitPullRequestIcon className="size-3" />
      )}
      {added > 0 && <span className="added">+{formatChangeCount(added)}</span>}
      {deleted > 0 && <span className="deleted">-{formatChangeCount(deleted)}</span>}
    </Button>
  )
}
