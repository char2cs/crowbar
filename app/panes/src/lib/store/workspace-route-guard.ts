import type { WorkspaceRouteKnowledge } from '@/lib/store/workspace-route-knowledge'

export function shouldRedirectUnknownWorkspace(
  route: { projectId: string; repoId: string; wsId: string | undefined },
  known: WorkspaceRouteKnowledge,
): boolean {
  const { wsId } = route
  if (!wsId) return false
  if (known.workspaceIds.includes(wsId)) return false
  return known.synced
}
