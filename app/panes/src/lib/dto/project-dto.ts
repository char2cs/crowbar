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

export interface ProjectDTO {
  id: string
  name: string
  path: string
  status: string
  lastActivity: string
  order?: number
  avatarUrl?: string
  avatarEmoji?: string
}
