export interface ProjectDto {
  id: string
  name: string
  path: string
  status: string
  lastActivity: string
  order?: number
  avatarUrl?: string
  avatarEmoji?: string
}
