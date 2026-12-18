import { readSelect, selectHomeTrees } from '@/core/entities/selection/select'
import { getHomeWorkspaceId } from '@/features/workspace/lib/home-workspace-resolver'

export function resolveHomeRowScope(
  id: string,
): { kind: 'chat' | 'folder'; projectId: string; homeWorkspaceId: string } | null {
  for (const [projectId, tree] of Object.entries(readSelect(selectHomeTrees))) {
    const kind = tree.chats.some((c) => c.id === id)
      ? 'chat'
      : tree.folders.some((f) => f.id === id)
        ? 'folder'
        : null
    const homeWorkspaceId = kind && getHomeWorkspaceId(projectId)
    if (kind && homeWorkspaceId) return { kind, projectId, homeWorkspaceId }
  }
  return null
}
