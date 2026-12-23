import { readSelect, selectRoots } from '@/core/entities/selection/select'

export function workspaceLabel(workspaceId: string): string {
  const folder = readSelect(selectRoots)[workspaceId]?.path.split('/').filter(Boolean).pop()
  return folder || workspaceId
}
