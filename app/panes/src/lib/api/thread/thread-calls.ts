import { apiFetch } from '@/lib/api/fetch'
import type { ThreadSpace } from '@/lib/api/thread/thread-space'
import { qualify } from '@/lib/host/host-path'

function threadPath({ id, hostId }: ThreadSpace, threadId: string, rest = ''): string {
  const space = encodeURIComponent(id)
  return qualify(hostId, `/v1/spaces/${space}/threads/${encodeURIComponent(threadId)}${rest}`)
}

export function deleteThread(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId), { method: 'DELETE' })
}

export function retryThread(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId, '/retry'), { method: 'POST' })
}

export function cancelThreadMove(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId, '/move/cancel'), { method: 'POST' })
}
