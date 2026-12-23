import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import type { NavigateFn } from './navigate-fn'
import { getActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { openChatInOwnPane } from '@/components/sidebar/drop/pane-drop-actions'
import { resolveHomeRowScope } from '@/core/entities/sidebar/home-rows'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'

function paneOpenSubject(chatId: string, workspaceId: string): SidebarRowType {
  return {
    id: chatId,
    kind: 'chat',
    parentId: null,
    order: 0,
    label: '',
    workspaceId,
    working: false,
    hasView: false,
  }
}

function openChatInOwnView(chatId: string, workspaceId: string): boolean {
  if (workspaceId !== getActiveWorkspaceId()) return false
  openChatInOwnPane(paneOpenSubject(chatId, workspaceId))
  return true
}

export function openChatRoute(chatId: string, navigate: NavigateFn): void {
  const homeRow = resolveHomeRowScope(chatId)
  if (homeRow) void openHomeChat(homeRow.projectId, homeRow.homeWorkspaceId, chatId, navigate)
}

export async function openHomeChat(
  projectId: string,
  homeWorkspaceId: string,
  chatId: string,
  navigate: NavigateFn,
): Promise<void> {
  if (openChatInOwnView(chatId, homeWorkspaceId)) return
  await navigate({ to: '/ide/$spaceId', params: { spaceId: projectId } })
  openChatInOwnPane(paneOpenSubject(chatId, isDraftChatId(chatId) ? homeWorkspaceId : chatId))
}
