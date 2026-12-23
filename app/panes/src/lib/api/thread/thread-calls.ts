import { apiFetch } from '@/lib/api/fetch'
import { threadPath, type ThreadSpace } from '@/lib/api/thread/thread-path'

export function deleteThread(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId), { method: 'DELETE' })
}

export function retryThread(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId, '/retry'), { method: 'POST' })
}

export function cancelThreadMove(space: ThreadSpace, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId, '/move/cancel'), { method: 'POST' })
}
