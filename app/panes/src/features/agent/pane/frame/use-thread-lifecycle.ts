import { useSyncExternalStore, type ComponentProps } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore, patchEntities } from '@/core/entities/entity/entity-store'
import {
  deletingThreads,
  operationsState,
  subscribeOperations,
} from '@/core/entities/operation/list/operations'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import type { Operation } from '@/core/entities/operation/operation'
import { holdRowRemoval } from '@/lib/store/local-operations'
import { entityKey } from '@/core/stream/scope/host-scope'
import { deleteThread, retryThread } from '@/lib/api/thread/thread-calls'
import type { ThreadSpace } from '@/lib/api/thread/thread-space'
import { report, UNREACHED } from '@/lib/errors/report'
import type { Problem } from '@/lib/errors/problem/problem'
import type { ThreadSignpost } from '@/features/agent/composer/signpost/thread-signpost'

const THREAD = 'thread'
const CREATE = 'thread.create'
const FAILED = 'failed'
const PENDING = 'pending'
const SUCCEEDED = 'succeeded'
const STILL_OPEN: readonly string[] = ['accepted', 'running']
const ENDED_BADLY: readonly string[] = [FAILED, 'lapsed']

function retryFailed(space: ThreadSpace, threadId: string): void {
  const key = entityKey(space.hostId, threadId)
  const undo = patchEntities(THREAD, { [key]: { state: PENDING } })
  void retryThread(space, threadId).catch((error: unknown) => {
    undo()
    report(error, { action: 'Could not retry that thread', fallback: UNREACHED })
  })
}

async function removeFailed(space: ThreadSpace, threadId: string): Promise<void> {
  const removal = holdRowRemoval({ kind: 'thread.remove', spaceId: space.id, threadId })
  try {
    await deleteThread(space, threadId)
    removal.settle()
  } catch (error) {
    removal.restore()
    report(error, { action: 'Could not delete that thread', fallback: UNREACHED })
  }
}

function createFailureOf(threadId: string): Problem | undefined {
  const failed = Object.values(operationsState().ops).filter(
    (op) => op.kind === CREATE && op.threadId === threadId && ENDED_BADLY.includes(op.state),
  )
  return failed.sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0]?.error
}

const isUnderWay = (op: Operation) =>
  op.local === true ? !ENDED_BADLY.includes(op.state) : STILL_OPEN.includes(op.state)

function hasCreate(threadId: string, matches: (op: Operation) => boolean): boolean {
  return Object.values(operationsState().ops).some(
    (op) => op.kind === CREATE && op.threadId === threadId && matches(op),
  )
}

const isStarting = (threadId: string) => hasCreate(threadId, isUnderWay)

const hasStarted = (threadId: string) => hasCreate(threadId, (op) => op.state === SUCCEEDED)

const isOpening = (threadId: string) => hasCreate(threadId, (op) => STILL_OPEN.includes(op.state))

export function useThreadDeleting(threadId: string): boolean {
  return useSyncExternalStore(subscribeOperations, () =>
    deletingThreads(operationsState()).has(threadId),
  )
}

export function useThreadPending(hostId: string, threadId: string): boolean {
  const state = useStore(entityStore, (s) => entityOf(s, THREAD, hostId, threadId)?.state)
  const opening = useSyncExternalStore(subscribeOperations, () => isOpening(threadId))
  return state ? state === PENDING : opening
}

export function useThreadLifecycle(
  hostId: string,
  threadId: string,
): ComponentProps<typeof ThreadSignpost>['lifecycle'] | undefined {
  const state = useStore(entityStore, (s) => entityOf(s, THREAD, hostId, threadId)?.state)
  const spaceId = useStore(entityStore, (s) => entityOf(s, THREAD, hostId, threadId)?.spaceId)
  const error = useSyncExternalStore(subscribeOperations, () => createFailureOf(threadId))
  const starting = useSyncExternalStore(subscribeOperations, () => isStarting(threadId))
  const started = useSyncExternalStore(subscribeOperations, () => hasStarted(threadId))
  const isRead = useStore(entityStore, (s) => isHostSynced(s, hostId))
  const unlisted = !state && (starting || (started && isRead))
  if (state === PENDING || unlisted) return { state: PENDING }
  if (state !== FAILED || !spaceId) return undefined
  const space = { id: spaceId, hostId }
  return {
    state,
    error,
    retry: () => retryFailed(space, threadId),
    remove: () => void removeFailed(space, threadId),
  }
}
