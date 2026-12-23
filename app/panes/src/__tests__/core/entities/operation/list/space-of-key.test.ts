import { beforeEach, describe, expect, it } from 'vitest'
import { isSpaceKey, isThreadKey, spaceOfKey } from '@/core/entities/operation/list/space-of-key'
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
