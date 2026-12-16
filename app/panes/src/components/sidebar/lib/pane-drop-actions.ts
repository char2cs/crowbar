import { toast } from '@/features/window/stores/toast-store'
import type { DropMode } from '@/components/tree-dnd/drop-core'
import type { SidebarPaneZone } from '@/components/sidebar/lib/sidebar-drag-hover'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { chatPaneIndex } from '@/features/panes/lib/view-selectors'
import { viewChatIds } from '@/features/panes/lib/view-state'
import { resolveChatProjectId } from '@/features/panes/lib/chat-project'
import { owningChatIdOfWorkspace } from '@/components/sidebar/lib/branch-row-id'
import { readSelect, selectRepos } from '@/core/entities/select'

function openRecentsEntryThenMerge(
  target: SidebarRow,
  targetChatId: string,
  dragged: readonly SidebarRow[],
): void {
  const findPaneFor = (chatId: string) =>
    chatPaneIndex(windowPaneStore.getState().panes).get(chatId)

  let targetPaneId = findPaneFor(targetChatId)
  if (!targetPaneId) {
    openChatInOwnPane(target)
    targetPaneId = findPaneFor(targetChatId)
  }
  if (!targetPaneId) return
  for (const subject of dragged) {
    if (paneChatSubject(subject)?.chatId === targetChatId) continue
    openChatIntoPane(subject, targetPaneId, 'center')
  }
}

interface RecentsReorder {
  subjects: ReadonlySet<string>
  targetViewId: string
  mode: 'before' | 'after'
  moved: Set<string>
}

function viewOfChat(chatId: string): string | null | undefined {
  const { panes } = windowPaneStore.getState()
  const paneId = chatPaneIndex(panes).get(chatId)
  return paneId ? panes[paneId]?.viewId : null
}

function reorderChatView(chatId: string, reorder: RecentsReorder): void {
  const state = windowPaneStore.getState()
  const paneId = chatPaneIndex(state.panes).get(chatId)
  const sourceViewId = paneId ? state.panes[paneId]?.viewId : null
  if (!paneId || !sourceViewId) return
  if (reorder.moved.has(sourceViewId)) return
  const viewChats = viewChatIds(state, sourceViewId)
  const sharedWithOthers =
    viewChats.length > 1 && !viewChats.every((id) => reorder.subjects.has(id))
  if (sharedWithOthers) state.paneActions.detachPane(paneId)
  if (!sharedWithOthers && sourceViewId === reorder.targetViewId) return
  const viewId = viewOfChat(chatId)
  if (!viewId || viewId === reorder.targetViewId) return
  reorder.moved.add(viewId)
  windowPaneStore.getState().paneActions.reorderView(viewId, reorder.targetViewId, reorder.mode)
}

function reorderRecentsEntries(
  subjectChatIds: readonly string[],
  targetChatId: string,
  mode: 'before' | 'after',
): void {
  const targetViewId = viewOfChat(targetChatId)
  if (!targetViewId) return
  const reorder = {
    subjects: new Set(subjectChatIds),
    targetViewId,
    mode,
    moved: new Set<string>(),
  }
  for (const chatId of subjectChatIds) reorderChatView(chatId, reorder)
}

export function performRecentsDrop(
  subjects: SidebarRow[],
  target: SidebarRow,
  mode: DropMode,
): void {
  const targetChatId = paneChatSubject(target)?.chatId
  if (!targetChatId) return
  const subjectChatIds = subjects.flatMap((s) => {
    const chatId = paneChatSubject(s)?.chatId
    return chatId ? [chatId] : []
  })
  if (subjectChatIds.length === 0) return
  if (mode === 'into') {
    openRecentsEntryThenMerge(target, targetChatId, subjects)
    return
  }
  reorderRecentsEntries(subjectChatIds, targetChatId, mode)
}

interface PaneChatSubject {
  chatId: string
  workspaceId: string
}

function paneChatSubject(row: SidebarRow): PaneChatSubject | null {
  if (row.kind === 'chat') {
    return row.workspaceId ? { chatId: row.id, workspaceId: row.workspaceId } : null
  }
  if (row.kind !== 'branch' || !row.workspaceId) return null
  const owner = owningChatIdOfWorkspace(readSelect(selectRepos), row.workspaceId)
  if (!owner) return null
  return { chatId: owner, workspaceId: row.workspaceId }
}

export function performSidebarPaneDrop(
  subjects: SidebarRow[],
  paneId: string,
  zone: SidebarPaneZone,
): void {
  for (const subject of subjects) {
    openChatIntoPane(subject, paneId, zone)
  }
}

export function openChatInOwnPane(subject: SidebarRow): void {
  const resolved = paneChatSubject(subject)
  if (!resolved) return
  windowPaneStore.getState().paneActions.openChat(resolved.chatId, {
    projectId: resolveChatProjectId(resolved.chatId, resolved.workspaceId) ?? undefined,
    workspaceId: resolved.workspaceId,
  })
}

function openChatIntoPane(subject: SidebarRow, paneId: string, zone: SidebarPaneZone): void {
  const resolved = paneChatSubject(subject)
  if (!resolved) return
  const { panes, views, paneActions } = windowPaneStore.getState()
  const target = panes[paneId]
  if (!target) return

  const targetProject = target.viewId ? views[target.viewId]?.projectId : undefined
  const subjectProject = resolveChatProjectId(resolved.chatId, resolved.workspaceId)
  const projectsKnown = targetProject && subjectProject
  if (projectsKnown && targetProject !== subjectProject) {
    toast.error('That chat belongs to a different space')
    return
  }
  paneActions.dropChatOnPane(resolved.chatId, paneId, zone, resolved.workspaceId)
}
