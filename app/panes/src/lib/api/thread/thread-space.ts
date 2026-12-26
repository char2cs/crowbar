import type { HostedSpace } from '@/core/entities/hosted-space'

export type ThreadSpace = Pick<HostedSpace, 'id' | 'hostId'>
