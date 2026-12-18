import { readSelect, selectWorkspaces } from '@/core/entities/selection/select'

export function workspaceLabel(workspaceId: string): string {
  const workspace = readSelect(selectWorkspaces)[workspaceId]
  const folder = workspace?.localPath?.split('/').filter(Boolean).pop()
  return folder || workspaceId
}
