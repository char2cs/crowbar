export interface RepoDto {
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
