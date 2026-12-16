import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
import { PushPinIcon, XIcon } from '@phosphor-icons/react'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { SidebarRow } from '@/components/sidebar/sidebar-row'
import { TAB_IDLE } from '@/components/layout/workspace-row-base'
import { useRecentsChat } from '@/components/sidebar/lib/use-recents-chat'
import { recentsChatIcon } from '@/components/sidebar/lib/recents-for-project'
import {
  TAB_ACTIVE,
  TAB_CLOSE,
  TAB_CLOSE_ICON_SIZE,
  TAB_FADE,
  TAB_SHELL,
} from '@/components/sidebar/lib/view-tab-classes'
import type { SidebarDrag } from '@/components/sidebar/hooks/use-sidebar-drag'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import type { ChatIconFields } from '@/components/sidebar/lib/chat-icon-index'
import { UNTITLED_CHAT_LABEL } from '@/features/agent/lib/chat-label'
import { isDraftChatId } from '@/features/agent/lib/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { viewMembers } from '@/features/panes/lib/view-state'
import type { ViewMember } from '@/features/panes/types/pane'
import { selectRepos, useSelect } from '@/core/entities/select'

const NO_ICON: Partial<ChatIconFields> = {}
const LOADING_CHAT_LABEL = 'Loading…'
const pendingLabel = (chatId: string) => (isDraftChatId(chatId) ? 'New thread' : LOADING_CHAT_LABEL)

export function useMemberRow(chatId: string, workspaceId: string): SidebarRowType {
  const icon = useSelect(useShallow((s) => recentsChatIcon(selectRepos(s), chatId) ?? NO_ICON))
  const known = useRecentsChat(workspaceId, chatId)
  const chat = known ?? { id: chatId, title: '', workspaceId, working: false }
  return {
    id: chat.id,
    parentId: null,
    order: 0,
    label: chat.title || (known ? UNTITLED_CHAT_LABEL : pendingLabel(chatId)),
    labelProvisional: !chat.title,
    workspaceId: chat.workspaceId,
    working: chat.working,
    hasView: false,
    kind: 'chat',
    ownsWorktree: false,
    ...icon,
  }
}

const memberKey = (m: ViewMember): string => `${m.chatId}\x00${m.workspaceId ?? ''}`
const parseMemberKey = (key: string): ViewMember => {
  const [chatId, workspaceId] = key.split('\x00')
  return { chatId, workspaceId: workspaceId || null }
}

interface ViewCloseControlProps {
  viewId: string
  pinned: boolean
  onClose: (viewId: string) => void
}

function ViewCloseControl({ viewId, pinned, onClose }: ViewCloseControlProps) {
  if (pinned) {
    return (
      <Button
        variant="ghost"
        data-no-dnd
        aria-label="Unpin tab"
        tooltip="Unpin tab"
        tooltipSide="bottom"
        onClick={() => windowPaneStore.getState().paneActions.setViewPinned(viewId, false)}
        className={cn(TAB_CLOSE, '!min-h-0 !min-w-0 !p-0 opacity-60')}
        tabIndex={-1}
        draggable={false}
      >
        <PushPinIcon className="pointer-events-none size-3.5 select-none fill-current text-secondary" />
      </Button>
    )
  }
  return (
    <button
      type="button"
      aria-label="Close view"
      onClick={() => onClose(viewId)}
      className={cn(TAB_CLOSE, 'hover:bg-sidebar-element-hover hover:text-foreground')}
    >
      <XIcon size={TAB_CLOSE_ICON_SIZE} />
    </button>
  )
}

interface ViewMemberRowsProps {
  members: string[]
  isShowing: boolean
  onOpen: () => void
  drag: SidebarDrag
  registerRow: (row: SidebarRowType) => () => void
}

function ViewMemberRows({ members, isShowing, onOpen, drag, registerRow }: ViewMemberRowsProps) {
  return members.map((member, i) => (
    <RecentsMemberRow
      key={parseMemberKey(member).chatId}
      member={parseMemberKey(member)}
      isShowing={isShowing}
      isSet={members.length >= 2}
      isLast={i === members.length - 1}
      onOpen={onOpen}
      drag={drag}
      registerRow={registerRow}
    />
  ))
}

export function RecentsViewRow({
  viewId,
  onFocus,
  onClose,
  drag,
  registerRow,
}: {
  viewId: string
  onFocus: (viewId: string) => void
  onClose: (viewId: string) => void
  drag: SidebarDrag
  registerRow: (row: SidebarRowType) => () => void
}) {
  const members = useStore(
    windowPaneStore,
    useShallow((s) => viewMembers(s, viewId).map(memberKey)),
  )
  const isShowing = useStore(windowPaneStore, (s) => s.activeViewId === viewId)
  const pinned = useStore(windowPaneStore, (s) => !!s.views[viewId]?.pinned)
  if (members.length === 0) return null
  const isSet = members.length >= 2

  return (
    <div
      data-view-showing={isShowing || undefined}
      data-testid={isSet ? `recents-set-${viewId}` : undefined}
      className={cn(TAB_SHELL, isShowing ? TAB_ACTIVE : TAB_IDLE)}
    >
      <ViewMemberRows
        members={members}
        isShowing={isShowing}
        onOpen={() => onFocus(viewId)}
        drag={drag}
        registerRow={registerRow}
      />
      <ViewCloseControl viewId={viewId} pinned={pinned} onClose={onClose} />
    </div>
  )
}

interface RecentsMemberRowProps {
  member: ViewMember
  isShowing: boolean
  isSet: boolean
  isLast: boolean
  onOpen: () => void
  drag: SidebarDrag
  registerRow: (row: SidebarRowType) => () => void
}

function RecentsMemberRow({
  member,
  isShowing,
  isSet,
  isLast,
  onOpen,
  drag,
  registerRow,
}: RecentsMemberRowProps) {
  const row = { ...useMemberRow(member.chatId, member.workspaceId ?? ''), hasView: !isShowing }
  const separated = !isLast && !isShowing

  return (
    <div
      data-testid={`recents-row-${row.id}`}
      ref={(el) => (el ? registerRow(row) : undefined)}
      className={cn(
        'relative min-w-0 flex-1 [&_[role=tab]]:hover:bg-transparent',
        isLast && TAB_FADE,
      )}
    >
      <SidebarRow
        row={row}
        depth={0}
        onOpen={onOpen}
        dragProps={drag.dragProps(row, { inRecents: true })}
        isDragging={drag.draggingIds.has(row.id)}
        isNestTarget={drag.nestTargetId === row.id}
        onPointerDownDrag={(e) => drag.onPointerDownDrag(row, e)}
        inlineRenameDisabled
        tab={isSet ? 'tab-member' : 'tab'}
      />
      {separated && (
        <span
          aria-hidden="true"
          className="pointer-events-none absolute right-0 top-1/2 h-4 w-px -translate-y-1/2 bg-foreground/15"
        />
      )}
    </div>
  )
}
