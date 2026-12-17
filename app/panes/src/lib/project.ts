export interface Project {
  id: string
  name: string
  path: string
  lastActivity: Date
  order?: number
  avatarUrl?: string
  avatarEmoji?: string
  hostId: string
}
