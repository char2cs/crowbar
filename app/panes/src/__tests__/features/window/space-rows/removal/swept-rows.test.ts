import { expect, it } from 'vitest'
import { levelsOf } from '@/features/window/space-rows/removal/levels'
import { threadRemoval } from '@/features/window/space-rows/removal/swept-rows'
import { rowFactsOf } from '@/features/window/space-rows/row-facts'
import { spaceTree } from '@/core/entities/sidebar/tree/space-tree'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const folders = [folderRecord({ id: 'wt', owner: 'git', forThread: 'git', parentThreadId: 'mid' })]
const threads = [
  threadRecord({ thread: 'top' }),
  threadRecord({ thread: 'mid', parentThreadId: 'top' }),
  threadRecord({ thread: 'git', folderId: 'wt', parentThreadId: 'mid' }),
  threadRecord({ thread: 'leaf', folderId: 'wt', parentThreadId: 'git' }),
]

it.each([
  ['a thread with both kinds below', 'top', { takes: true, keeps: true }],
  ['a thread with a worktree below', 'mid', { takes: false, keeps: true }],
  ['a worktree’s thread', 'git', { takes: true, keeps: false }],
  ['a thread with nothing below', 'leaf', { takes: false, keeps: false }],
])('says what removing %s does', (_, id, does) => {
  const tree = spaceTree(folders, threads, [])
  const factsOf = rowFactsOf({
    spaceId: 's1',
    hostId: 'local',
    folders: Object.fromEntries(folders.map((data) => [data.id, { v: 1, data }])),
    threads: Object.fromEntries(threads.map((data) => [data.thread, { v: 1, data }])),
    decorations: undefined,
  })
  const facts = new Map(tree.map((row) => [row.id, factsOf(row)]))

  expect(threadRemoval(levelsOf(tree), facts, id)).toEqual(does)
})
