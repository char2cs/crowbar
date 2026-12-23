import { readSelect, selectTrees } from '@/core/entities/selection/select'

export function resolveHomeRowScope(
  id: string,
): { kind: 'chat' | 'folder'; projectId: string; homeWorkspaceId: string } | null {
  for (const [projectId, rows] of Object.entries(readSelect(selectTrees))) {
    const row = rows.find((r) => r.id === id)
    if (row) return { kind: row.kind, projectId, homeWorkspaceId: projectId }
  }
  return null
}
