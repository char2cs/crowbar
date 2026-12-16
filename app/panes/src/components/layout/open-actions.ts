import type { Chat, Folder, Repo, Workspace } from '@/core/entities/repo-types'
import { treeUiStore } from '@/features/workspace/tree/tree-ui-store'
import type { DragSubject } from './removal-plan'
import type { NavigateFn } from './navigate-fn'
import { getActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { workspaceIdOfBranchRow } from '@/components/sidebar/lib/branch-row-id'
import { toast } from '@/features/window/stores/toast-store'
import { openChatInOwnPane } from '@/components/sidebar/lib/pane-drop-actions'
import { resolveHomeRowScope } from '@/core/entities/home-rows'
import { renderedProjectRows } from '@/components/sidebar/lib/rendered-rows'
import { chatNotLoadedYet } from '@/components/sidebar/lib/row-actions'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'

const FOLDER_KIND = 'folder'

interface ResolvedRow {
  repo: Repo
  subject: DragSubject
}

export function resolveChatRow(
  repos: readonly Repo[],
  id: string,
): { repo: Repo; chat: Chat } | null {
  if (workspaceIdOfBranchRow(repos, id) !== null) return null
  for (const repo of repos) {
    const chat = repo.chats?.find((c) => c.id === id)
    if (chat) return { repo, chat }
  }
  return null
}

function isOpenableWorkspaceOfRepo(repo: Repo, wsId: string | null): string | null {
  if (!wsId) return null
  if (wsId === repo.defaultWorkspaceId) return wsId
  return repo.workspaces.some((w) => w.id === wsId) ? wsId : null
}

function workspaceSubject(repo: Repo, ws: Workspace, id: string): DragSubject {
  const locked = ws.status === 'locked'
  return { kind: 'workspace', id, repoId: repo.id, locked, parentId: ws.parentId }
}

function folderSubject(repo: Repo, folder: Folder, id: string): DragSubject {
  return { kind: FOLDER_KIND, id, repoId: repo.id, parentId: folder.parentId }
}

function resolveRepoRow(repo: Repo, id: string, rowId: string): ResolvedRow | null {
  const ws = repo.workspaces.find((w) => w.id === rowId)
  if (ws) return { repo, subject: workspaceSubject(repo, ws, rowId) }
  const folder = repo.folders?.find((f) => f.id === id)
  if (folder) return { repo, subject: folderSubject(repo, folder, id) }
  if (repo.defaultWorkspaceId !== rowId) return null
  return { repo, subject: { kind: 'workspace', id: rowId, repoId: repo.id } }
}

export function resolveRow(repos: readonly Repo[], id: string): ResolvedRow | null {
  const rowId = workspaceIdOfBranchRow(repos, id) ?? id
  for (const repo of repos) {
    const row = resolveRepoRow(repo, id, rowId)
    if (row) return row
  }
  return null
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
  const found = resolveRow(repos, workspaceId)
  if (!found?.repo.projectId) return false
  if (openChatInOwnView(chatId, workspaceId)) return true
  void navigateThenOpenChat(
    navigate,
    { projectId: found.repo.projectId, repoId: found.repo.id, wsId: workspaceId },
    chatId,
  )
  return true
}

interface OpenContext {
  repos: readonly Repo[]
  navigate: NavigateFn
  toggle: () => void
}

type HomeRowScope = NonNullable<ReturnType<typeof resolveHomeRowScope>>

function openHomeRow(homeRow: HomeRowScope, id: string, ctx: OpenContext): boolean {
  if (homeRow.kind === FOLDER_KIND) {
    ctx.toggle()
    return false
  }
  return openChatRoute(ctx.repos, id, homeRow.homeWorkspaceId, ctx.navigate)
}

function openChatRow(chatRow: { repo: Repo }, id: string, ctx: OpenContext): boolean {
  const { projectId } = chatRow.repo
  const rowWsId = projectId
    ? (renderedProjectRows(projectId, ctx.repos).find((r) => r.id === id)?.workspaceId ?? null)
    : null
  const wsId = isOpenableWorkspaceOfRepo(chatRow.repo, rowWsId)
  if (!wsId || !chatRow.repo.projectId) {
    ctx.toggle()
    return false
  }
  return openChatRoute(ctx.repos, id, wsId, ctx.navigate)
}

function openBranchRow(found: ResolvedRow, ctx: OpenContext): boolean {
  const { repo, subject } = found
  if (subject.kind === FOLDER_KIND) {
    ctx.toggle()
    return false
  }
  if (!repo.projectId) return false
  const isRepoHome = subject.id === repo.defaultWorkspaceId
  if (isRepoHome || subject.locked) {
    ctx.toggle()
    return false
  }
  const workspace = repo.workspaces.find((w) => w.id === subject.id)
  if (workspace?.owningChatId) {
    return openChatRoute(ctx.repos, workspace.owningChatId, subject.id, ctx.navigate)
  }
  toast.error(chatNotLoadedYet('open', workspace?.branch))
  return false
}

export function handleOpen(
  id: string,
  repos: readonly Repo[],
  navigate: NavigateFn,
  { fold = true }: { fold?: boolean } = {},
): boolean {
  const toggle = () => {
    if (fold) treeUiStore.getState().toggleChatRow(id)
  }
  const ctx = { repos, navigate, toggle }
  const homeRow = resolveHomeRowScope(id)
  if (homeRow) return openHomeRow(homeRow, id, ctx)
  const chatRow = resolveChatRow(repos, id)
  if (chatRow) return openChatRow(chatRow, id, ctx)
  const found = resolveRow(repos, id)
  return found ? openBranchRow(found, ctx) : false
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
