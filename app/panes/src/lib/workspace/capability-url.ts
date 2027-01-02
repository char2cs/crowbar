import { entityStore } from '@/core/entities/entity/entity-store'
import { isSpaceKey, spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { entityKey } from '@/core/stream/scope/host-scope'
import { qualify } from '@/lib/host/host-path'
import { hostIdForWorkspace } from '@/lib/host/host-resolve'

class SpaceNotRecordedError extends Error {
  constructor(readonly key: string) {
    super(`no space known for ${key}`)
    this.name = 'SpaceNotRecordedError'
  }
}

const spaceThreads = (spaceId: string) => `/v1/spaces/${encodeURIComponent(spaceId)}/threads`

const threadPath = (threadId: string) => `/v1/threads/${encodeURIComponent(threadId)}`

type CapabilityLeaf = 'files' | 'terminals' | 'slash-catalog'

function rootBase(key: string, leaf: CapabilityLeaf): string {
  const root = isSpaceKey(key) ? `/v1/spaces/${encodeURIComponent(key)}` : threadPath(key)
  return qualify(hostIdForWorkspace(key), `${root}/${leaf}`)
}

export function filesBaseForWorkspace(wsId: string): string {
  return rootBase(wsId, 'files')
}

export function slashCatalogForWorkspace(wsId: string): string {
  return rootBase(wsId, 'slash-catalog')
}

export function terminalsBaseForWorkspace(wsId: string): string {
  return rootBase(wsId, 'terminals')
}

export function chatTerminalsBaseForWorkspace(wsId: string, chatId: string): string {
  return qualify(hostIdForWorkspace(wsId), `${threadPath(chatId)}/terminals`)
}

export function lspBaseForWorkspace(wsId: string): string {
  return qualify(hostIdForWorkspace(wsId), `${threadPath(wsId)}/lsp`)
}

export function threadsBaseForWorkspace(wsId: string): string {
  const spaceId = spaceOfKey(wsId)
  if (!spaceId) throw new SpaceNotRecordedError(wsId)
  return qualify(hostIdForWorkspace(wsId), spaceThreads(spaceId))
}

export function chatBaseOn(hostId: string, chatId: string): string {
  const { byKind } = entityStore.getState()
  const at = entityKey(hostId, chatId)
  const spaceId =
    byKind.thread[at]?.data.spaceId ?? byKind.chat[at]?.data.spaceId ?? spaceOfKey(chatId)
  if (!spaceId) throw new SpaceNotRecordedError(chatId)
  return qualify(hostId, `${spaceThreads(spaceId)}/${encodeURIComponent(chatId)}`)
}
