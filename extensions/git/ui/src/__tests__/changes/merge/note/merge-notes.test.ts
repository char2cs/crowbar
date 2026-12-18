import { describe, expect, it } from 'vitest'
import { mergeNotes } from '@/changes/merge/note/merge-notes'
import type { MergeBox } from '@/changes/merge/card/merge-box'

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: [],
  work: 'idle',
  working: null,
  error: null,
}

describe('mergeNotes', () => {
  it.each([
    ['nothing to say', {}, { conflicts: false, failure: null }, []],
    [
      'the reasons in order, muted before errors',
      { blocked: 'parent is locked', working: 'agent is working', error: 'broke' },
      { conflicts: false, failure: 'refused' },
      [
        { text: 'parent is locked', tone: 'muted' },
        { text: 'agent is working', tone: 'muted' },
        { text: 'broke', tone: 'negative' },
        { text: 'refused', tone: 'negative' },
      ],
    ],
    [
      'a conflict after the merge',
      {},
      { conflicts: true, failure: null },
      [{ text: 'Conflicts with main — resolve them first.', tone: 'muted' }],
    ],
  ])('%s', (_name, overrides, local, expected) => {
    expect(mergeNotes({ ...BOX, ...overrides }, local)).toEqual(expected)
  })
})
