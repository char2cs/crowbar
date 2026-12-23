import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import type { HostedSpace } from '@/core/entities/hosted-space'

type SpaceRef = Pick<HostedSpace, 'id' | 'hostId'>

const POST = 'POST'

const JSON_TYPE = { 'Content-Type': 'application/json' }

const pathIn = ({ id, hostId }: SpaceRef, rest: string) =>
  qualify(hostId, `/v1/spaces/${encodeURIComponent(id)}${rest}`)

const folderPath = (space: SpaceRef, folderId: string, rest = '') =>
  pathIn(space, `/folders/${encodeURIComponent(folderId)}${rest}`)

const threadPath = (space: SpaceRef, threadId: string, rest = '') =>
  pathIn(space, `/threads/${encodeURIComponent(threadId)}${rest}`)

export function postFolder(
  space: SpaceRef,
  folder: { id: string; name: string; parentId: string },
): Promise<unknown> {
  const headers = { ...JSON_TYPE, 'Idempotency-Key': folder.id }
  const init = { method: POST, headers, body: JSON.stringify(folder) }
  return apiFetch(pathIn(space, '/folders'), init)
}

export function patchFolder(
  space: SpaceRef,
  folderId: string,
  change: { name?: string; parentId?: string; order?: number },
): Promise<unknown> {
  const init = { method: 'PATCH', headers: JSON_TYPE, body: JSON.stringify(change) }
  return apiFetch(folderPath(space, folderId), init)
}

export function deleteFolder(space: SpaceRef, folderId: string): Promise<unknown> {
  return apiFetch(folderPath(space, folderId), { method: 'DELETE' })
}

export function retryFolder(space: SpaceRef, folderId: string): Promise<unknown> {
  const headers = { 'Idempotency-Key': crypto.randomUUID() }
  return apiFetch(folderPath(space, folderId, '/retry'), { method: POST, headers })
}

export function deleteThread(space: SpaceRef, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId), { method: 'DELETE' })
}

export function postCancelMove(space: SpaceRef, threadId: string): Promise<unknown> {
  return apiFetch(threadPath(space, threadId, '/move/cancel'), { method: POST })
}
