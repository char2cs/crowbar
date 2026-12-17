export interface RepoDTO {
  id: string
  projectId: string
  name: string
  path: string
  avatarLabel: string
  avatarColor: string
  avatarUrl: string
  avatarEmoji: string
  order?: number
  folderId?: string
  deleting?: boolean
}

export interface FolderDTO {
  id: string
  repoId: string
  projectId: string
  parentId?: string
  name: string
  order: number
  createdAt?: string
  status?: string
}
