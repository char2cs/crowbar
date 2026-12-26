import { beforeEach, describe, expect, it } from 'vitest'
import { streamOperation, resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import {
  putLocalOperation,
  selectEntityBusy,
  operationsState,
} from '@/core/entities/operation/list/operations'
import { type Operation } from '@/core/entities/operation/operation'

function op(over: Partial<Operation>): Operation {
  return {
    id: 'op1',
    kind: 'git.push',
    spaceId: 's1',
    threadId: 'ws1',
    label: 'Push main',
    state: 'accepted',
    items: [],
    dismissed: false,
    version: 1,
    createdAt: '2026-10-28T12:00:00Z',
    updatedAt: '2026-10-28T12:00:00Z',
    ...over,
  }
}

const state = () => operationsState()

beforeEach(() => resetOperations())

describe('operations store', () => {
  it('a frame inserts an operation that is busy for its thread and items', () => {
    streamOperation(op({ items: [{ id: 'c1', label: 'a', state: 'running' }] }))

    expect(state().ops.op1.label).toBe('Push main')
    expect(selectEntityBusy(state(), 'ws1')).toBe(true)
    expect(selectEntityBusy(state(), 'c1')).toBe(true)
    expect(selectEntityBusy(state(), 's1')).toBe(false)
  })

  it.each([
    [{ threadId: undefined, folderId: 'f1' }, 'f1'],
    [{ threadId: undefined }, 's1'],
  ])('an operation %j names %s', (subject, named) => {
    streamOperation(op(subject))
    expect(selectEntityBusy(state(), named)).toBe(true)
  })

  it('an older daemon reply never replaces a newer one', () => {
    putLocalOperation(op({ state: 'failed', version: 3 }))
    putLocalOperation(op({ state: 'running', version: 2 }))

    expect(state().ops.op1.state).toBe('failed')
  })

  it('a daemon reply that trails its stream frame is ignored', () => {
    streamOperation(op({ state: 'succeeded', version: 3 }))
    putLocalOperation(op({ state: 'accepted', version: 1 }))

    expect(state().ops.op1.state).toBe('succeeded')
    expect(useLocalOperationsStore.getState().ops).toEqual({})
  })

  it('a server frame replaces the local operation with the same id', () => {
    putLocalOperation(op({ version: 0, local: true, label: 'Push' }))
    streamOperation(op({ version: 1 }))

    expect(state().ops.op1.local).toBeUndefined()
    expect(state().ops.op1.label).toBe('Push main')
    putLocalOperation(op({ version: 0, local: true, state: 'failed' }))
    expect(state().ops.op1.state).toBe('accepted')
  })

  it('a reconnect never drops a local operation still in flight', () => {
    putLocalOperation(op({ id: 'mine', version: 0, local: true }))
    streamOperation(op({ id: 'other', version: 4, state: 'succeeded' }))

    expect(state().ops.mine.state).toBe('accepted')
    expect(state().ops.mine.local).toBe(true)
  })

  it.each([
    ['accepted', 1, true],
    ['running', 2, true],
    ['succeeded', 3, false],
    ['failed', 4, false],
    ['lapsed', 5, false],
    ['cancelled', 6, false],
  ] as const)(
    'selectEntityBusy for an operation %s at version %i is %s',
    (opState, version, busy) => {
      streamOperation(op({ state: opState, version }))
      expect(selectEntityBusy(state(), 'ws1')).toBe(busy)
      expect(selectEntityBusy(state(), 'ws2')).toBe(false)
    },
  )
})
