import type { HostedSpace } from '@/core/entities/hosted-space'
import { qualify } from '@/lib/host/host-path'

export type ThreadSpace = Pick<HostedSpace, 'id' | 'hostId'>

export function threadPath({ id, hostId }: ThreadSpace, threadId: string, rest = ''): string {
  const space = encodeURIComponent(id)
  return qualify(hostId, `/v1/spaces/${space}/threads/${encodeURIComponent(threadId)}${rest}`)
}
