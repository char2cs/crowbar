import { problemOf } from '@/lib/errors/problem'
import {
  putLocalOperation,
  operationsState,
  type EntityRef,
  type Operation,
  type OperationItem,
} from '@/core/entities/operations'

export type OperationReply = { operation: Operation } | { items: OperationItem[] }

export interface OperationStart {
  kind: string
  subject: EntityRef
  projectId: string
  label: string
  items?: OperationItem[]
}

export function operationHeaders(opId: string): Record<string, string> {
  return { 'Idempotency-Key': opId }
}

function settleLocal(id: string, change: Partial<Operation>): void {
  const held = operationsState().ops[id]
  if (!held?.local) return
  putLocalOperation({ ...held, ...change, updatedAt: new Date().toISOString() })
}

export function runOperation(
  start: OperationStart,
  send: (opId: string) => Promise<OperationReply | undefined>,
): Operation {
  const now = new Date().toISOString()
  const local: Operation = {
    ...start,
    id: crypto.randomUUID(),
    state: 'accepted',
    items: start.items ?? [],
    dismissed: false,
    version: 0,
    createdAt: now,
    updatedAt: now,
    local: true,
  }
  putLocalOperation(local)
  void send(local.id).then(
    (reply) => {
      if (reply && 'operation' in reply) putLocalOperation(reply.operation)
      else settleLocal(local.id, { state: 'succeeded', items: reply?.items ?? local.items })
    },
    (err: unknown) => settleLocal(local.id, { state: 'failed', error: problemOf(err) }),
  )
  return local
}
