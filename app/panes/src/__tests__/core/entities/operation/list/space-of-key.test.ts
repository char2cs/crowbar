import { beforeEach, describe, expect, it } from 'vitest'
import {
  isAwaitingCreate,
  isSpaceKey,
  isThreadKey,
  spaceOfKey,
} from '@/core/entities/operation/list/space-of-key'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1' })])
  putEntities('thread', [threadRecord({ thread: 't', spaceId: 's1' })])
})

describe('a root key', () => {
  it.each([
    ['a Space', 's1', 's1', true, false],
    ['a thread', 't', 's1', false, true],
    ['nothing known', 'x', undefined, false, false],
    ['empty', '', undefined, false, false],
  ])('that names %s', (_, key, spaceId, isSpace, isThread) => {
    expect(spaceOfKey(key)).toBe(spaceId)
    expect(isSpaceKey(key)).toBe(isSpace)
    expect(isThreadKey(key)).toBe(isThread)
  })
})

describe('a thread the daemon is still creating', () => {
  const create = (threadId: string, state: 'accepted' | 'running' | 'succeeded') => ({
    id: threadId,
    kind: 'thread.create',
    label: 'New thread',
    spaceId: 's1',
    threadId,
    state,
    items: [],
    dismissed: false,
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
  })

  it.each([
    ['accepted and not listed', 'n', 'accepted' as const, true],
    ['running and not listed', 'n', 'running' as const, true],
    ['created', 'n', 'succeeded' as const, false],
    ['listed', 't', 'running' as const, false],
  ])('is awaited when %s by the stream’s own word', (_, threadId, state, awaited) => {
    putEntities('operation', [create(threadId, state)])
    expect(isAwaitingCreate(threadId)).toBe(awaited)
  })
})
