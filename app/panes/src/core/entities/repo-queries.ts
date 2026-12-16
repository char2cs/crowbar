import type { Repo } from '@/core/entities/repo-types'

export function isWorkspaceLockedInSidebar(repos: Repo[], wsId: string | null): boolean {
  if (!wsId) return false
  for (const repo of repos) {
    if (repo.defaultWorkspaceId === wsId) return repo.defaultWorkspaceStatus === 'locked'
    const ws = repo.workspaces.find((w) => w.id === wsId)
    if (ws) return ws.status === 'locked'
  }
  return false
}

export function holdsWorkspace(repo: Repo, wsId: string): boolean {
  return repo.defaultWorkspaceId === wsId || repo.workspaces.some((w) => w.id === wsId)
}
