import { beforeEach, describe, expect, it } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'
import { streamOperation, resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { operationsState, subscribeOperations } from '@/core/entities/operation/list/operations'
import { type Operation } from '@/core/entities/operation/operation'
import { runOperation } from '@/core/entities/operation/list/run-operation'
import { type OperationReply } from '@/core/entities/operation/operation-reply'

const push = {
  kind: 'git.push',
  spaceId: 's1',
  threadId: 'ws1',
  label: 'Push',
}

function deferred() {
  let resolve!: (reply: OperationReply) => void
  let reject!: (err: unknown) => void
  const promise = new Promise<OperationReply>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function server(id: string, over: Partial<Operation>): Operation {
  return {
    ...push,
    id,
    state: 'accepted',
    items: [],
    dismissed: false,
    version: 1,
    createdAt: '2026-10-28T12:00:00Z',
    updatedAt: '2026-10-28T12:00:00Z',
    ...over,
  }
}

const ops = () => operationsState().ops

beforeEach(() => {
  resetOperations()
})

describe('runOperation', () => {
  it('inserts a local accepted operation before send resolves', () => {
    const reply = deferred()
    let sentAs = ''
    const op = runOperation(push, (id) => {
      sentAs = id
      return reply.promise
    })

    expect(sentAs).toBe(op.id)
    expect(ops()[op.id]).toMatchObject({ state: 'accepted', local: true, label: 'Push' })
  })

  it('names the local operation by the id its start gives', () => {
    const reply = deferred()
    const op = runOperation({ ...push, id: 't1' }, () => reply.promise)

    expect(op.id).toBe('t1')
    expect(ops().t1).toMatchObject({ local: true })
  })

  it('a 202 reply adopts the server operation', async () => {
    const op = runOperation(push, async (id) => ({
      operation: server(id, { label: 'Push main' }),
    }))

    await whenSettledOrState(op.id, (o) => !o.local)
    expect(ops()[op.id]).toMatchObject({ label: 'Push main', version: 1 })
    expect(ops()[op.id].local).toBeUndefined()
  })

  it('a synchronous reply settles the local operation with its items', async () => {
    const item = {
      id: 'c1',
      label: 'a',
      state: 'succeeded' as const,
    }
    const op = runOperation(push, async () => ({ items: [item] }))

    await whenSettledOrState(op.id, (o) => o.state === 'succeeded')
    expect(ops()[op.id].items).toEqual([item])
  })

  it.each([
    [409, 'conflict', 'no remote'],
    [500, 'internal', 'daemon down'],
  ])(
    'a send refused with %i fails the local operation with the problem',
    async (status, code, message) => {
      const op = runOperation(push, async () => {
        throw new ApiError(message, status, code)
      })

      await whenSettledOrState(op.id, (o) => o.state === 'failed')
      expect(ops()[op.id]).toMatchObject({ state: 'failed', error: { code, message } })
    },
  )
})

function subscribeUntil(done: () => boolean, then: () => void) {
  const stop = subscribeOperations(() => {
    if (!done()) return
    stop()
    then()
  })
}

function whenSettledOrState(id: string, match: (op: Operation) => boolean): Promise<void> {
  const done = () => {
    const op = operationsState().ops[id]
    return op !== undefined && match(op)
  }
  if (done()) return Promise.resolve()
  return new Promise<void>((resolve) => subscribeUntil(done, resolve))
}

describe('an operation a paired host runs', () => {
  it("settles on host-1's frame for it, which replaces the local one", async () => {
    const reply = deferred()
    const op = runOperation(push, () => reply.promise)
    streamOperation(server(op.id, { state: 'succeeded', version: 2 }), 'host-1')

    expect(ops()[op.id]).toMatchObject({ state: 'succeeded', version: 2 })
    expect(ops()[op.id]?.local).toBeUndefined()
  })
})
