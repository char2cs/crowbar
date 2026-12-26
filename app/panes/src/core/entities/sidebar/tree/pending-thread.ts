import type { Operation } from '@/core/entities/operation/operation'
import type { OperationState } from '@/core/entities/operation/operation-state'

const FAILED: OperationState = 'failed'
const DRAWN: readonly OperationState[] = ['accepted', 'running', FAILED]

export interface PendingThread {
  id: string
  parentId?: string
  label: string
  failure?: string
}

function isDrawn(op: Operation): boolean {
  if (op.kind !== 'thread.create' || op.dismissed) return false
  if (op.local === true) return op.state !== FAILED
  return DRAWN.includes(op.state)
}

export function pendingThreads(ops: readonly Operation[], spaceId: string): PendingThread[] {
  return ops.flatMap((op) => {
    const isListed = op.spaceId === spaceId && isDrawn(op)
    if (!isListed || !op.threadId) return []
    const failure = op.state === FAILED ? (op.error?.message ?? op.label) : undefined
    const parentId = op.parentThreadId || op.folderId
    return [{ id: op.threadId, parentId, label: op.label, failure }]
  })
}
