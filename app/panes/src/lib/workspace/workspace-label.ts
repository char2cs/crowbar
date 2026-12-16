import { readSelect, selectWorkspaces } from '@/core/entities/select'

export function workspaceLabel(workspaceId: string): string {
  const workspace = readSelect(selectWorkspaces)[workspaceId]
  const folder = workspace?.localPath?.split('/').filter(Boolean).pop()
  return workspace?.branch || folder || workspaceId
}
