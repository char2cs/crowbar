import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { entityKey, splitHostKey } from '@/core/stream/scope/host-scope'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import type { Operation } from '@/core/entities/operation/operation'
import type { OperationState } from '@/core/entities/operation/operation-state'
import type { OperationsState } from '@/core/entities/operation/list/operations-state'

type ServerOperations = EntityState['byKind']['operation']

function serverWins(reply: Operation | undefined, held: Operation): boolean {
  return !reply || Boolean(reply.local) || (reply.version ?? 0) <= (held.version ?? 0)
}

function mergeServerOperations(
  local: Record<string, Operation>,
  server: ServerOperations,
): Record<string, Operation> {
  const winners = Object.entries(server).flatMap(([key, held]) => {
    const { id } = splitHostKey(key)
    return serverWins(local[id], held.data) ? [[id, held.data] as const] : []
  })
  return { ...local, ...Object.fromEntries(winners) }
}

function hostsOf(server: ServerOperations): Record<string, string> {
  return Object.fromEntries(
    Object.keys(server).map((key) => {
      const { hostId, id } = splitHostKey(key)
      return [id, hostId]
    }),
  )
}

function memoizedOperationsState(): () => OperationsState {
  let memo:
    | {
        server: ServerOperations
        local: Record<string, Operation>
        view: OperationsState
      }
    | undefined
  return () => {
    const server = entityStore.getState().byKind.operation
    const local = useLocalOperationsStore.getState().ops
    if (memo?.server === server && memo.local === local) return memo.view
    const ops = mergeServerOperations(local, server)
    memo = { server, local, view: { ops, hostOf: hostsOf(server) } }
    return memo.view
  }
}

export const operationsState = memoizedOperationsState()

export function subscribeOperations(listener: () => void): () => void {
  const stopServer = entityStore.subscribe((s, prev) => {
    if (s.byKind.operation !== prev.byKind.operation) listener()
  })
  const stopLocal = useLocalOperationsStore.subscribe(listener)
  return () => {
    stopServer()
    stopLocal()
  }
}

function supersedes(held: Operation | undefined, op: Operation): boolean {
  const heldIsReply = held !== undefined && !held.local
  return heldIsReply && !op.local && (op.version ?? 0) <= (held.version ?? 0)
}

function isSupersededByStream(op: Operation): boolean {
  const hostId = operationsState().hostOf[op.id]
  const streamed = hostId
    ? entityStore.getState().byKind.operation[entityKey(hostId, op.id)]
    : undefined
  const streamedIsAtLeastAsNew =
    streamed !== undefined && (streamed.data.version ?? 0) >= (op.version ?? 0)
  return streamed !== undefined && (op.local === true || streamedIsAtLeastAsNew)
}

export function putLocalOperation(op: Operation): void {
  if (isSupersededByStream(op)) return
  useLocalOperationsStore.setState((s) => {
    if (supersedes(s.ops[op.id], op)) return s
    return { ops: { ...s.ops, [op.id]: op } }
  })
}

const ACTIVE_STATES: Readonly<Partial<Record<OperationState, true>>> = {
  accepted: true,
  running: true,
}

export const THREAD_DELETE = 'thread.delete'
const DELETE_UNDONE: readonly OperationState[] = ['failed', 'lapsed', 'cancelled']

export function deletingThreads(s: OperationsState): Set<string> {
  return new Set(
    Object.values(s.ops).flatMap((op) =>
      op.kind === THREAD_DELETE && !DELETE_UNDONE.includes(op.state) && op.threadId
        ? [op.threadId]
        : [],
    ),
  )
}

function names(op: Operation, entityId: string): boolean {
  const subject = op.threadId ?? op.folderId ?? op.spaceId
  return subject === entityId || op.items.some((item) => item.id === entityId)
}

export function selectEntityBusy(s: OperationsState, entityId: string): boolean {
  return Object.values(s.ops).some((op) => ACTIVE_STATES[op.state] && names(op, entityId))
}
