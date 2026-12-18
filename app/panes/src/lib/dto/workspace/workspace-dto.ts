import type { WorkspaceProvisioning } from '@/lib/dto/workspace/workspace-provisioning'
import type { WorkspaceStatusDto } from '@/lib/dto/workspace/workspace-status-dto'

export interface WorkspaceDto {
  id: string
  repoId: string
  projectId: string
  parentId: string
  status: WorkspaceStatusDto
  working: boolean
  isDefault?: boolean
  added: number
  deleted: number
  mergeConflicts: boolean
  prUrl: string
  prTitle: string
  localPath?: string
  heldByPath?: string
  provisioning: WorkspaceProvisioning
  folderId?: string
  order?: number
  createdAt?: string
  owningChatId?: string
}
