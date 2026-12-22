export interface Space {
  id: string
  name: string
  root: string
  order: number
  avatarEmoji?: string
  avatarUrl?: string
}

export interface HostedSpace extends Space {
  hostId: string
}
