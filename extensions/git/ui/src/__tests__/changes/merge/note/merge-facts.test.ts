import { describe, expect, it } from 'vitest'
import {
  canCommit,
  canMerge,
  commitLabel,
  confirmLabel,
  mergeTitle,
  offersCommit,
  showsMergeContent,
} from '@/changes/merge/note/merge-facts'
import type { MergeBox } from '@/changes/merge/card/merge-box'

function box(overrides: Partial<MergeBox>): MergeBox {
  return {
    parent: 'main',
    merged: false,
    strategy: 'merge',
    blocked: null,
    uncommitted: 0,
    work: 'idle',
    working: null,
    error: null,
    ...overrides,
  }
}

const BOXES: [string, Partial<MergeBox>, string, string, boolean, boolean][] = [
  ['open', {}, 'Merge into main', 'Create merge commit', true, false],
  ['merged', { merged: true }, 'Merged into main', 'Create merge commit', false, false],
  [
    'blocked',
    { blocked: 'Nothing to merge yet' },
    'Merge into main',
    'Create merge commit',
    false,
    false,
  ],
  ['merging', { work: 'merging' }, 'Merge into main', 'Merging…', false, false],
  ['squash', { strategy: 'squash' }, 'Merge into main', 'Squash & merge', true, false],
  ['uncommitted', { uncommitted: 1 }, 'Merge into main', 'Create merge commit', true, true],
  ['no parent', { parent: null }, 'Merge', 'Create merge commit', true, false],
]

const COMMITS: [string, MergeBox['work'], number | null, string, boolean][] = [
  ['files still to come', 'idle', null, 'Commit', false],
  ['none ticked', 'idle', 0, 'Commit 0 changes', false],
  ['one ticked', 'idle', 1, 'Commit 1 change', true],
  ['four ticked', 'idle', 4, 'Commit 4 changes', true],
  ['committing', 'committing', 4, 'Committing…', false],
  ['merging', 'merging', 2, 'Commit 2 changes', false],
]

describe('merge facts', () => {
  it.each(BOXES)('%s box', (_name, overrides, title, confirm, mergeable, commit) => {
    const merge = box(overrides)
    expect(mergeTitle(merge)).toBe(title)
    expect(confirmLabel(merge)).toBe(confirm)
    expect(canMerge(merge)).toBe(mergeable)
    expect(offersCommit(merge)).toBe(commit)
    expect(showsMergeContent(merge)).toBe(!merge.merged)
  })

  it.each(COMMITS)('commit button, %s', (_name, work, ticked, label, can) => {
    const merge = box({ work })
    expect(commitLabel(merge, ticked)).toBe(label)
    expect(canCommit(merge, ticked)).toBe(can)
  })
})
