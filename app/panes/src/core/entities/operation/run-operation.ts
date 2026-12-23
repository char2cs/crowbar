import { problemOf } from '@/lib/errors/problem/problem'
import { putLocalOperation, operationsState } from '@/core/entities/operation/list/operations'
import type { Operation } from '@/core/entities/operation/operation'
import type { OperationReply } from '@/core/entities/operation/operation-reply'
import type { OperationStart } from '@/core/entities/operation/operation-start'

export function operationHeaders(opId: string): Record<string, string> {
  return { 'Idempotency-Key': opId }
}

function settleLocal(id: string, change: Partial<Operation>): void {
  const held = operationsState().ops[id]
  if (!held?.local) return
  putLocalOperation({ ...held, ...change, updatedAt: new Date().toISOString() })
}

function settleReply(local: Operation, reply: OperationReply | undefined): void {
  if (reply && 'operation' in reply) {
    putLocalOperation(reply.operation)
    return
  }
  settleLocal(local.id, { state: 'succeeded', items: reply?.items ?? local.items })
}

export function runOperation(
  start: OperationStart,
  send: (opId: string) => Promise<OperationReply | undefined>,
): Operation {
  const now = new Date().toISOString()
  const local: Operation = {
    ...start,
    id: start.id ?? crypto.randomUUID(),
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
      settleReply(local, reply)
    },
    (err: unknown) => settleLocal(local.id, { state: 'failed', error: problemOf(err) }),
  )
  return local
}
