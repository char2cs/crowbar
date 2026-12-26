import { useEffect } from 'react'
import { toast } from '@/features/window/stores/notice/toast-store'
import { operationsState, subscribeOperations } from '@/core/entities/operation/list/operations'
import { type Operation } from '@/core/entities/operation/operation'
import { type OperationState } from '@/core/entities/operation/operation-state'
import { reportDaemonRefusal } from '@/lib/ws/connection/connection-store'

function reason(op: Operation): string | undefined {
  if (op.error?.code !== 'partial') {
    return (op.error ?? op.items.find((item) => item.error)?.error)?.message
  }
  const failed = op.items.flatMap((item) =>
    item.error ? [`${item.label} — ${item.error.message}`] : [],
  )
  return failed.length ? `${op.error.message}: ${failed.join('; ')}` : op.error.message
}

const PHASE = { snapshot: 'snapshot', live: 'live' } as const

type Phase = (typeof PHASE)[keyof typeof PHASE]

function isNews(op: Operation, before: OperationState | undefined, phase: Phase): boolean {
  const alreadyHandled = op.dismissed || before === 'failed'
  if (op.state !== 'failed' || alreadyHandled) return false
  const seenBefore = before !== undefined
  const firstSeenLive = phase === PHASE.live && !op.snapshot
  return seenBefore || firstSeenLive
}

function announceFailure(op: Operation) {
  if (op.error && reportDaemonRefusal(op.error)) return
  toast.show({
    key: op.id,
    type: 'error',
    message: `${op.label} failed`,
    description: reason(op),
  })
}

function observe(seen: Map<string, OperationState>, ops: Record<string, Operation>, phase: Phase) {
  for (const op of Object.values(ops)) {
    const before = seen.get(op.id)
    seen.set(op.id, op.state)
    if (isNews(op, before, phase)) announceFailure(op)
  }
}

function watchOperations(): () => void {
  const seen = new Map<string, OperationState>()
  observe(seen, operationsState().ops, PHASE.snapshot)
  return subscribeOperations(() => observe(seen, operationsState().ops, PHASE.live))
}

export function OperationsWatcher() {
  useEffect(watchOperations, [])
  return null
}
