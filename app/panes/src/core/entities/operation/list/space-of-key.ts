import { entityStore } from '@/core/entities/entity/entity-store'
import { operationsState } from '@/core/entities/operation/list/operations'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { hostSources } from '@/lib/host/host-sources'

const heldId = (records: object, id: string) =>
  Object.keys(records).find((key) => splitHostKey(key).id === id)

export function isSpaceKey(key: string): boolean {
  return heldId(entityStore.getState().byKind.space, key) !== undefined
}

export function spaceOfKey(key: string): string | undefined {
  if (!key) return undefined
  if (isSpaceKey(key)) return key
  const { thread, chat } = entityStore.getState().byKind
  const threadKey = heldId(thread, key)
  const chatKey = heldId(chat, key)
  if (threadKey) return thread[threadKey].data.spaceId
  if (chatKey) return chat[chatKey].data.spaceId
  const created = Object.values(operationsState().ops).find(
    (op) => op.kind === 'thread.create' && op.threadId === key,
  )
  return created?.spaceId ?? hostSources().recalledThread(key)?.spaceId
}

export function isAwaitingCreate(threadId: string): boolean {
  if (heldId(entityStore.getState().byKind.thread, threadId)) return false
  const op = Object.values(operationsState().ops).find(
    (held) => held.kind === 'thread.create' && held.threadId === threadId,
  )
  return op?.state === 'accepted' || op?.state === 'running'
}

export function isThreadKey(key: string): boolean {
  return spaceOfKey(key) !== undefined && !isSpaceKey(key)
}
