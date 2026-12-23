import type { Space } from '@/core/entities/wire/space'

export interface HostedSpace extends Space {
  hostId: string
}
