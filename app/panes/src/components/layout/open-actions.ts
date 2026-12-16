import type { useNavigate } from '@tanstack/react-router'
import type { Repo } from '@/core/entities/repo-types'
import { getActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { openChatInOwnPane } from '@/components/sidebar/lib/pane-drop-actions'
import { resolveHomeRowScope } from '@/core/entities/home-rows'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'

export type NavigateFn = ReturnType<typeof useNavigate>

function repoOfWorkspace(repos: readonly Repo[], workspaceId: string): Repo | undefined {
  return repos.find(
    (repo) =>
      repo.workspaces.some((w) => w.id === workspaceId) || repo.defaultWorkspaceId === workspaceId,
  )
}

function paneOpenSubject(chatId: string, workspaceId: string): SidebarRowType {
  return {
    id: chatId,
    kind: 'chat',
    parentId: null,
    order: 0,
    label: '',
    ownsWorktree: false,
    workspaceId,
    working: false,
    hasView: false,
  }
}

export function openChatInOwnView(chatId: string, workspaceId: string): boolean {
  if (workspaceId !== getActiveWorkspaceId()) return false
  openChatInOwnPane(paneOpenSubject(chatId, workspaceId))
  return true
}

export async function navigateThenOpenChat(
  navigate: NavigateFn,
  params: { projectId: string; repoId: string; wsId: string },
  chatId: string,
): Promise<void> {
  await navigate({ to: '/ide/$projectId/$repoId/$wsId', params })
  openChatInOwnPane(paneOpenSubject(chatId, params.wsId))
}

export function openChatRoute(
  repos: readonly Repo[],
  chatId: string,
  workspaceId: string,
  navigate: NavigateFn,
): boolean {
  const homeRow = resolveHomeRowScope(chatId)
  if (homeRow) {
    void openHomeChat(homeRow.projectId, homeRow.homeWorkspaceId, chatId, navigate)
    return true
  }
  const repo = repoOfWorkspace(repos, workspaceId)
  if (!repo?.projectId) return false
  if (openChatInOwnView(chatId, workspaceId)) return true
  void navigateThenOpenChat(
    navigate,
    { projectId: repo.projectId, repoId: repo.id, wsId: workspaceId },
    chatId,
  )
  return true
}

export async function openHomeChat(
  projectId: string,
  homeWorkspaceId: string,
  chatId: string,
  navigate: NavigateFn,
): Promise<void> {
  if (openChatInOwnView(chatId, homeWorkspaceId)) return
  await navigate({ to: '/ide/$projectId/home', params: { projectId } })
  openChatInOwnPane(paneOpenSubject(chatId, homeWorkspaceId))
}
