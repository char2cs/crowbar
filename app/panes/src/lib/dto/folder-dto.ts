export interface FolderDto {
  id: string
  repoId: string
  projectId: string
  parentId?: string
  name: string
  order: number
  createdAt?: string
  status?: string
}
