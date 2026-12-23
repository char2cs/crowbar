import { useSyncExternalStore, type ComponentProps } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore, patchEntities } from '@/core/entities/entity/entity-store'
import {
  operationsState,
  putLocalOperation,
  subscribeOperations,
} from '@/core/entities/operation/list/operations'
import { forgetLocalOperation } from '@/lib/store/local-operations'
import type { Operation } from '@/core/entities/operation/operation'
import { entityKey } from '@/core/stream/scope/host-scope'
import { apiFetch } from '@/lib/api/fetch'
import { qualify } from '@/lib/host/host-path'
import { report, UNREACHED } from '@/lib/errors/report'
import type { Problem } from '@/lib/errors/problem/problem'
import type { ThreadSignpost } from '@/features/agent/composer/signpost/thread-signpost'

const THREAD = 'thread'
const FAILED = 'failed'
const DELETE_KIND = 'thread.delete'
const ENDED_BADLY: readonly string[] = [FAILED, 'lapsed']

interface ThreadAddress {
  hostId: string
  spaceId: string
  threadId: string
}

function threadPath({ hostId, spaceId, threadId }: ThreadAddress): string {
  const space = encodeURIComponent(spaceId)
  return qualify(hostId, `/v1/spaces/${space}/threads/${encodeURIComponent(threadId)}`)
}

function send(path: string, method: string, undo: () => void, action: string): Promise<boolean> {
  return apiFetch(path, { method }).then(
    () => true,
    (error: unknown) => {
      undo()
      report(error, { action, fallback: UNREACHED })
      return false
    },
  )
}

function retryThread(address: ThreadAddress): void {
  const key = entityKey(address.hostId, address.threadId)
  const undo = patchEntities(THREAD, { [key]: { state: 'pending' } })
  void send(`${threadPath(address)}/retry`, 'POST', undo, 'Could not retry that thread')
}

function deletion({ spaceId, threadId }: ThreadAddress): Operation {
  const now = new Date().toISOString()
  return {
    id: crypto.randomUUID(),
    kind: DELETE_KIND,
    label: 'Delete thread',
    spaceId,
    threadId,
    state: 'accepted',
    items: [],
    dismissed: false,
    version: 0,
    createdAt: now,
    updatedAt: now,
    local: true,
  }
}

async function deleteThread(address: ThreadAddress): Promise<void> {
  const op = deletion(address)
  putLocalOperation(op)
  const undo = () => forgetLocalOperation(op.id)
  const path = threadPath(address)
  const accepted = await send(path, 'DELETE', undo, 'Could not delete that thread')
  if (accepted) putLocalOperation({ ...op, state: 'succeeded' })
}

function createFailureOf(threadId: string): Problem | undefined {
  const failed = Object.values(operationsState().ops).filter(
    (op) =>
      op.kind === 'thread.create' && op.threadId === threadId && ENDED_BADLY.includes(op.state),
  )
  return failed.sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0]?.error
}

function isDeleting(threadId: string): boolean {
  return Object.values(operationsState().ops).some(
    (op) => op.kind === DELETE_KIND && op.threadId === threadId && !ENDED_BADLY.includes(op.state),
  )
}

export function useThreadDeleting(threadId: string): boolean {
  return useSyncExternalStore(subscribeOperations, () => isDeleting(threadId))
}

export function useThreadLifecycle(
  hostId: string,
  threadId: string,
): ComponentProps<typeof ThreadSignpost>['lifecycle'] | undefined {
  const state = useStore(entityStore, (s) => entityOf(s, THREAD, hostId, threadId)?.state)
  const spaceId = useStore(entityStore, (s) => entityOf(s, THREAD, hostId, threadId)?.spaceId)
  const error = useSyncExternalStore(subscribeOperations, () => createFailureOf(threadId))
  if (state === 'pending') return { state }
  if (state !== FAILED || !spaceId) return undefined
  const address = { hostId, spaceId, threadId }
  return {
    state,
    error,
    retry: () => retryThread(address),
    remove: () => void deleteThread(address),
  }
}
