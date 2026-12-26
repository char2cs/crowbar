import { create } from 'zustand'
import type { Operation } from '@/core/entities/operation/operation'

export const useLocalOperationsStore = create<{ ops: Record<string, Operation> }>()(() => ({
  ops: {},
}))

export function forgetLocalOperation(id: string, version = 0): void {
  useLocalOperationsStore.setState((s) => {
    const held = s.ops[id]
    if (!held) return s
    const newerThanForgotten = !held.local && (held.version ?? 0) > version
    if (newerThanForgotten) return s
    const ops = { ...s.ops }
    delete ops[id]
    return { ops }
  })
}

export function forgetUnstreamedReplies(streamed: (id: string) => boolean): void {
  useLocalOperationsStore.setState((s) => {
    const gone = Object.values(s.ops).filter((op) => !op.local && !streamed(op.id))
    if (gone.length === 0) return s
    const ops = { ...s.ops }
    for (const op of gone) delete ops[op.id]
    return { ops }
  })
}

type RowRemoval = Pick<Operation, 'spaceId' | 'folderId' | 'threadId'> & {
  kind: 'folder.remove' | 'thread.remove' | 'row.hold'
}

export function holdRowRemoval(removal: RowRemoval): { settle: () => void; restore: () => void } {
  const id = crypto.randomUUID()
  const now = new Date().toISOString()
  const op: Operation = {
    ...removal,
    id,
    label: '',
    state: 'accepted',
    items: [],
    dismissed: false,
    version: 0,
    createdAt: now,
    updatedAt: now,
    local: true,
  }
  useLocalOperationsStore.setState((s) => ({ ops: { ...s.ops, [id]: op } }))
  return {
    settle: () =>
      useLocalOperationsStore.setState((s) => ({
        ops: { ...s.ops, [id]: { ...op, state: 'succeeded' } },
      })),
    restore: () => forgetLocalOperation(id),
  }
}

export function isRemovingThread(threadId: string): boolean {
  return Object.values(useLocalOperationsStore.getState().ops).some(
    (op) => op.threadId === threadId && (op.kind === 'thread.remove' || op.kind === 'row.hold'),
  )
}
