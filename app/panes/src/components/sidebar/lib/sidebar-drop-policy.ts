import {
  ALL_MODES,
  EDGE_BAND_CONTAINER,
  EDGE_BAND_HEAVY,
  NO_MODES,
  REORDER_MODES,
  resolvesToFirstChild,
  type AllowedModes,
  type DropPolicy,
} from '@/components/tree-dnd/drop-core'
import { readSelect, selectRepos } from '@/core/entities/select'
import type { Repo } from '@/core/entities/repo-types'
import { selectEntityBusy, operationsState } from '@/core/entities/operations'
import { isWorkspaceLockedInSidebar } from '@/core/entities/repo-queries'
import { entityStore } from '@/core/entities/entity-store'
import {
  owningChatIdOfWorkspace,
  workspaceIdOfBranchRow,
} from '@/components/sidebar/lib/branch-row-id'
import { resolveHomeRowScope } from '@/core/entities/home-rows'
import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'
import { legacyTreeIndex } from '@/features/workspace/tree/legacy-tree-index'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

interface RowScope {
  repoId: string
  projectId: string | undefined
}

type DropTargetRow = SidebarRow & { inRecents?: boolean }

const CHAT_KIND = 'chat'
const FOLDER_KIND = 'folder'
const BRANCH_KIND = 'branch'
const CONTAINER_KINDS: readonly string[] = [CHAT_KIND, FOLDER_KIND, BRANCH_KIND]

export function resolveRowRepo(repos: readonly Repo[], rowId: string): RowScope | null {
  const id = workspaceIdOfBranchRow(repos, rowId) ?? rowId
  const repo = repos.find(
    (r) =>
      r.defaultWorkspaceId === id ||
      r.workspaces.some((w) => w.id === id) ||
      r.folders?.some((f) => f.id === id),
  )
  return repo ? { repoId: repo.id, projectId: repo.projectId } : null
}

export function resolveChatRepo(repos: readonly Repo[], chatId: string): RowScope | null {
  const repo = repos.find((r) => r.chats?.some((c) => c.id === chatId))
  return repo ? { repoId: repo.id, projectId: repo.projectId } : null
}

function repoOfHeaderRow(repos: readonly Repo[], rowId: string): Repo | null {
  const workspaceId = workspaceIdOfBranchRow(repos, rowId) ?? rowId
  return repos.find((r) => r.defaultWorkspaceId === workspaceId) ?? null
}

function nearestBranchAnchor(repo: Repo, rowId: string): string {
  const index = legacyTreeIndex([repo], null)
  const seen = new Set<string>()
  let cursor = workspaceIdOfBranchRow([repo], rowId) ?? rowId
  while (cursor !== '' && !seen.has(cursor)) {
    seen.add(cursor)
    const node = index.node(cursor)
    if (!node || node.kind === 'repo') return ''
    if (node.kind === 'workspace') return cursor
    cursor = node.parentId
  }
  return ''
}

export function projectOfRow(repos: readonly Repo[], rowId: string): string | null {
  return (
    resolveHomeRowScope(rowId)?.projectId ??
    resolveRowRepo(repos, rowId)?.projectId ??
    resolveChatRepo(repos, rowId)?.projectId ??
    null
  )
}

function folderWorkspace(repos: readonly Repo[], repo: Repo, folderId: string): string | null {
  const anchor = nearestBranchAnchor(repo, folderId)
  if (anchor === '') return repo.defaultWorkspaceId ?? null
  return workspaceIdOfBranchRow(repos, anchor) ?? anchor
}

function workspaceInRepo(
  repos: readonly Repo[],
  repo: Repo,
  containerId: string,
): string | null | undefined {
  if (repo.defaultWorkspaceId === containerId) return containerId
  if (repo.workspaces.some((w) => w.id === containerId)) return containerId
  if (repo.folders?.some((f) => f.id === containerId)) {
    return folderWorkspace(repos, repo, containerId)
  }
  const chat = repo.chats?.find((c) => c.id === containerId)
  return chat ? (chat.workspaceId ?? null) : undefined
}

export function workspaceOfContainer(
  repos: readonly Repo[],
  projectId: string | null,
  containerId: string,
): string | null {
  if (containerId === '') return projectId ? getHomeWorkspaceId(projectId) : null
  const home = resolveHomeRowScope(containerId)
  if (home) return home.homeWorkspaceId
  const owned = workspaceIdOfBranchRow(repos, containerId)
  if (owned) return owned
  for (const repo of repos) {
    const found = workspaceInRepo(repos, repo, containerId)
    if (found !== undefined) return found
  }
  return null
}

function chatModes(
  repos: readonly Repo[],
  subjects: readonly SidebarRow[],
  target: DropTargetRow,
): AllowedModes {
  if (!CONTAINER_KINDS.includes(target.kind)) return NO_MODES
  const { chat } = entityStore.getState().byKind
  if (!subjects.some((s) => s.working || chat[s.id]?.data.working)) return ALL_MODES
  const projectId = projectOfRow(repos, target.id)
  const leaves = (containerId: string) => {
    const dest = workspaceOfContainer(repos, projectId, containerId)
    return dest !== null && subjects.every((s) => s.workspaceId !== dest)
  }
  const reorder = leaves(target.parentId ?? '')
  return { before: reorder, after: reorder, into: leaves(target.id) }
}

function blocksDrop(subjects: readonly SidebarRow[], target: DropTargetRow): boolean {
  if (subjects.length === 0) return true
  const ops = operationsState()
  if (subjects.some((s) => s.workspaceId && selectEntityBusy(ops, s.workspaceId))) return true
  const allChats = subjects.every((s) => s.kind === CHAT_KIND)
  const workingBlocked = subjects.some((s) => s.working) && (target.inRecents || !allChats)
  if (workingBlocked) return true
  if (subjects.some((s) => s.id === target.id)) return true
  const kind = subjects[0].kind
  return !target.inRecents && subjects.some((s) => s.kind !== kind)
}

function recentsModes(subjects: readonly SidebarRow[]): AllowedModes {
  const droppable = subjects.every((s) => s.kind === CHAT_KIND || s.kind === BRANCH_KIND)
  return droppable ? ALL_MODES : NO_MODES
}

function homeFolderModes(
  repos: readonly Repo[],
  subjects: readonly SidebarRow[],
  target: DropTargetRow,
): AllowedModes | null {
  const scopes = subjects.map((s) => resolveHomeRowScope(s.id))
  if (scopes.every((s) => s === null)) return null
  const homeScopes = scopes.filter((s) => s !== null)
  if (homeScopes.length !== scopes.length) return NO_MODES
  const projectId = homeScopes[0].projectId
  if (homeScopes.some((s) => s.projectId !== projectId)) return NO_MODES
  if (target.kind === BRANCH_KIND) {
    return repoOfHeaderRow(repos, target.id)?.projectId === projectId ? REORDER_MODES : NO_MODES
  }
  const targetHome = resolveHomeRowScope(target.id)
  if (!targetHome || targetHome.projectId !== projectId) return NO_MODES
  return ALL_MODES
}

function repoIconModes(
  repos: readonly Repo[],
  repoIcon: NonNullable<SidebarRow['repoIcon']>,
  target: DropTargetRow,
): AllowedModes {
  if (target.kind === BRANCH_KIND) {
    const targetRepo = repoOfHeaderRow(repos, target.id)
    return targetRepo && targetRepo.projectId === repoIcon.projectId ? REORDER_MODES : NO_MODES
  }
  const targetHome = resolveHomeRowScope(target.id)
  if (!targetHome || targetHome.projectId !== repoIcon.projectId) return NO_MODES
  const containerId = target.parentId ?? ''
  const containerIsRepoSafe =
    containerId === '' || resolveHomeRowScope(containerId)?.kind === FOLDER_KIND
  return {
    before: containerIsRepoSafe,
    after: containerIsRepoSafe,
    into: target.kind === FOLDER_KIND,
  }
}

function sharesScope(
  repos: readonly Repo[],
  subjects: readonly SidebarRow[],
  targetScope: RowScope,
): boolean {
  return subjects.every((subject) => {
    const subjectScope = resolveRowRepo(repos, subject.id)
    if (!subjectScope) return false
    if (subjectScope.projectId !== targetScope.projectId) return false
    return subjectScope.repoId === targetScope.repoId || !subject.ownsWorktree
  })
}

function folderModes(
  repo: Repo,
  subjects: readonly SidebarRow[],
  target: DropTargetRow,
): AllowedModes {
  const subjectAnchor = nearestBranchAnchor(repo, subjects[0].id)
  if (subjects.some((s) => nearestBranchAnchor(repo, s.id) !== subjectAnchor)) return NO_MODES
  const reorderOk = subjectAnchor === nearestBranchAnchor(repo, target.parentId ?? '')
  const intoOk = subjectAnchor === nearestBranchAnchor(repo, target.id)
  return { before: reorderOk, after: reorderOk, into: intoOk }
}

function needsAnchorGuard(repos: Repo[], subjects: readonly SidebarRow[]): boolean {
  const hasLocked = subjects.some((s) => isWorkspaceLockedInSidebar(repos, s.workspaceId))
  const hasNoOwner = subjects.some(
    (s) =>
      s.kind === BRANCH_KIND &&
      !!s.workspaceId &&
      owningChatIdOfWorkspace(repos, s.workspaceId) === null,
  )
  return hasLocked || hasNoOwner
}

function anchoredModes(
  repo: Repo,
  subjects: readonly SidebarRow[],
  target: DropTargetRow,
): AllowedModes {
  const subjectAnchor = nearestBranchAnchor(repo, subjects[0].parentId ?? '')
  if (subjects.some((s) => nearestBranchAnchor(repo, s.parentId ?? '') !== subjectAnchor)) {
    return NO_MODES
  }
  const reorderOk = subjectAnchor === nearestBranchAnchor(repo, target.parentId ?? '')
  const intoOk =
    target.kind === FOLDER_KIND && subjectAnchor === nearestBranchAnchor(repo, target.id)
  return {
    before: reorderOk,
    after: reorderOk && !resolvesToFirstChild(target, 'after'),
    into: intoOk,
  }
}

function repoScopedModes(
  repos: Repo[],
  subjects: readonly SidebarRow[],
  target: DropTargetRow,
): AllowedModes {
  const targetScope =
    resolveRowRepo(repos, target.id) ??
    (target.kind === CHAT_KIND ? resolveChatRepo(repos, target.id) : null)
  if (!targetScope) return NO_MODES
  if (!sharesScope(repos, subjects, targetScope)) return NO_MODES
  const repo = repos.find((r) => r.id === targetScope.repoId)
  if (subjects[0].kind === FOLDER_KIND && repo) return folderModes(repo, subjects, target)
  if (!needsAnchorGuard(repos, subjects)) return ALL_MODES
  return repo ? anchoredModes(repo, subjects, target) : NO_MODES
}

function allowedModes(subjects: readonly SidebarRow[], target: DropTargetRow): AllowedModes {
  if (blocksDrop(subjects, target)) return NO_MODES
  if (target.inRecents) return recentsModes(subjects)
  const repos = readSelect(selectRepos)
  const kind = subjects[0].kind
  if (kind === CHAT_KIND) return chatModes(repos, subjects, target)
  const homeModes = kind === FOLDER_KIND ? homeFolderModes(repos, subjects, target) : null
  if (homeModes) return homeModes
  const repoIcon = subjects[0].repoIcon
  const isSingleBranch = kind === BRANCH_KIND && subjects.length === 1
  if (isSingleBranch && repoIcon) {
    return repoIconModes(repos, repoIcon, target)
  }
  return repoScopedModes(repos, subjects, target)
}

function edgeBandFor(kind: string): number {
  return kind === FOLDER_KIND ? EDGE_BAND_CONTAINER : EDGE_BAND_HEAVY
}

export const SIDEBAR_DROP_POLICY: DropPolicy<SidebarRow, DropTargetRow> = {
  allowedModes,
  edgeBandFor,
}
