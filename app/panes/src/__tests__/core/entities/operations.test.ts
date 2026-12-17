import { beforeEach, describe, expect, it } from 'vitest'
import { streamOperation, resetOperations } from '@/__tests__/__fixtures__/operations'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { putLocalOperation, selectEntityBusy, operationsState } from '@/core/entities/operations'
import { type Operation } from '@/core/entities/operation'

function op(over: Partial<Operation>): Operation {
  return {
    id: 'op1',
    kind: 'git.push',
    subject: { kind: 'workspace', id: 'ws1' },
    projectId: 'p1',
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
  it('a frame inserts an operation and indexes it under its subject and items', () => {
    streamOperation(
      op({ items: [{ ref: { kind: 'chat', id: 'c1' }, label: 'a', state: 'running' }] }),
    )

    expect(state().ops.op1.label).toBe('Push main')
    expect(state().latestFor).toEqual({ ws1: 'op1', c1: 'op1' })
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

  it('selectEntityBusy is true only while an operation naming the entity is accepted or running', () => {
    streamOperation(op({ state: 'accepted' }))
    expect(selectEntityBusy(state(), 'ws1')).toBe(true)
    expect(selectEntityBusy(state(), 'ws2')).toBe(false)

    streamOperation(op({ state: 'running', version: 2 }))
    expect(selectEntityBusy(state(), 'ws1')).toBe(true)

    streamOperation(op({ state: 'succeeded', version: 3 }))
    expect(selectEntityBusy(state(), 'ws1')).toBe(false)
  })

  it('the newest operation is by time, whatever the offset or precision its timestamp is written in', () => {
    streamOperation(op({ id: 'later', state: 'failed', createdAt: '2026-10-28T12:30:00Z' }))
    streamOperation(
      op({ id: 'earlier', state: 'succeeded', createdAt: '2026-10-28T21:00:00.5+09:00' }),
    )
    expect(state().latestFor.ws1).toBe('later')

    streamOperation(op({ id: 'newest', state: 'succeeded', createdAt: '2026-10-28T12:30:00.1Z' }))
    expect(state().latestFor.ws1).toBe('newest')
  })
})
