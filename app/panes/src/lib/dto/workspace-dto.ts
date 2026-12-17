type WorkspaceStatusDTO =
  'new' | 'locked' | 'pr-conflicts' | 'deleted' | 'pr-merged' | 'pr-open' | 'pr-closed'

export interface WorkspaceDto {
  id: string
  repoId: string
  projectId: string
  branch: string
  parentId: string
  forkPointSha: string
  status: WorkspaceStatusDTO
  working: boolean
  isDefault?: boolean
  added: number
  deleted: number
  mergeStrategy: string
  canMergeLocally: boolean
  mergeConflicts: boolean
  prUrl: string
  prTitle: string
  localPath?: string
  heldByPath?: string
  provisioning: WorkspaceProvisioning
  kind?: 'git' | 'home'
  folderId?: string
  order?: number
  createdAt?: string
  owningChatId?: string
}

type WorkspaceProvisioning = 'provisioned' | 'placeholder' | 'shared'
