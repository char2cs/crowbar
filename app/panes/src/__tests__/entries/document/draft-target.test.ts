import { describe, expect, it } from 'vitest'
import { draftOf, NO_DRAFT } from '@/entries/document/draft-target'

describe('draftOf', () => {
  it.each([
    ['no params name no target', {}, NO_DRAFT],
    [
      'every param is read',
      { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' },
      { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' },
    ],
    [
      'an unknown mode is a new thread',
      { spaceId: 's1', mode: 'sideways' },
      { ...NO_DRAFT, spaceId: 's1' },
    ],
    ['develop params are ignored', { projectId: 'p', workspaceId: 'w', parentId: 'x' }, NO_DRAFT],
  ])('%s', (_name, params, expected) => {
    expect(draftOf(params)).toEqual(expected)
  })
})
