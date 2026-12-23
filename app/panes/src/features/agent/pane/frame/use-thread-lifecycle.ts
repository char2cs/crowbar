import { useSyncExternalStore } from 'react'
import { useStore } from 'zustand'
import {
  dropEntity,
  entityOf,
  entityStore,
  patchEntities,
} from '@/core/entities/entity/entity-store'
import { operationsState, subscribeOperations } from '@/core/entities/operation/list/operations'
import { entityKey } from '@/core/stream/scope/host-scope'
import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { report, UNREACHED } from '@/lib/errors/report'
import type { Problem } from '@/lib/errors/problem/problem'
import type { ThreadLifecycle } from '@/features/agent/composer/signpost/thread-signpost'

interface ThreadAddress {
  hostId: string
  spaceId: string
  threadId: string
}

function threadPath({ hostId, spaceId, threadId }: ThreadAddress): string {
  const space = encodeURIComponent(spaceId)
  return qualify(hostId, `/v1/spaces/${space}/threads/${encodeURIComponent(threadId)}`)
}

function send(path: string, method: string, undo: () => void, action: string): void {
  void apiFetch(path, { method }).catch((error: unknown) => {
    undo()
    report(error, { action, fallback: UNREACHED })
  })
}

function retryThread(address: ThreadAddress): void {
  const key = entityKey(address.hostId, address.threadId)
  const undo = patchEntities('thread', { [key]: { state: 'pending' } })
  send(`${threadPath(address)}/retry`, 'POST', undo, 'Could not retry that thread')
}

function deleteThread(address: ThreadAddress): void {
  const undo = dropEntity('thread', entityKey(address.hostId, address.threadId))
  send(threadPath(address), 'DELETE', undo, 'Could not delete that thread')
}

function createFailureOf(threadId: string): Problem | undefined {
  const failed = Object.values(operationsState().ops).filter(
    (op) => op.kind === 'thread.create' && op.threadId === threadId && op.state === 'failed',
  )
  return failed.sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0]?.error
}

export function useThreadLifecycle(hostId: string, threadId: string): ThreadLifecycle | undefined {
  const state = useStore(entityStore, (s) => entityOf(s, 'thread', hostId, threadId)?.state)
  const spaceId = useStore(entityStore, (s) => entityOf(s, 'thread', hostId, threadId)?.spaceId)
  const error = useSyncExternalStore(subscribeOperations, () => createFailureOf(threadId))
  if (state === 'pending') return { state }
  if (state !== 'failed' || !spaceId) return undefined
  const address = { hostId, spaceId, threadId }
  return {
    state,
    error,
    retry: () => retryThread(address),
    remove: () => deleteThread(address),
  }
}
