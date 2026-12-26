import { describe, expect, it } from 'vitest'
import { pendingThreads } from '@/core/entities/sidebar/tree/pending-thread'
import type { Operation } from '@/core/entities/operation/operation'

const create = (over: Partial<Operation> = {}): Operation => ({
  id: 'new',
  kind: 'thread.create',
  label: 'New thread',
  spaceId: 's1',
  threadId: 'new',
  state: 'running',
  items: [],
  dismissed: false,
  createdAt: '2026-12-22T12:00:00Z',
  updatedAt: '2026-12-22T12:00:00Z',
  ...over,
})

describe('pendingThreads', () => {
  it.each([
    ['its Space', 's1', [{ id: 'new', parentId: 'f', label: 'New thread' }]],
    ['another Space', 's2', []],
  ])('lists a create under %s', (_, spaceId, rows) => {
    expect(pendingThreads([create({ folderId: 'f' })], spaceId)).toMatchObject(rows)
  })

  it.each([
    [{ state: 'cancelled' }, 0],
    [{ state: 'lapsed' }, 0],
    [{ dismissed: true }, 0],
    [{ kind: 'git.push' }, 0],
    [{ state: 'failed', error: { code: 'internal', message: 'no' } }, 1],
    [{ state: 'failed', local: true }, 0],
  ] as const)('draws %j %i times', (over, drawn) => {
    expect(pendingThreads([create(over)], 's1')).toHaveLength(drawn)
  })
})
