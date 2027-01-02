import { expect, it } from 'vitest'
import { removalsOf } from '@/features/window/space-rows/removal/removal-rules'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { removal } from '@/__tests__/__fixtures__/entities/removal'

const stored = { v: 1, data: folderRecord({ id: 'f' }) }
const listed = { v: 1, data: threadRecord({ thread: 't' }) }

it.each([
  ['a removed thread', removal({ kind: 'thread.remove', threadId: 't' }), ['t']],
  ['a held row by its thread', removal({ kind: 'row.hold', folderId: 'f', threadId: 't' }), ['t']],
  ['a removed folder', removal({ kind: 'folder.remove', folderId: 'f' }), ['f']],
  ['nothing once the row is gone', removal({ kind: 'thread.remove', threadId: 'left' }), []],
  ['nothing of another Space', removal({ kind: 'thread.remove', threadId: 't', spaceId: 'x' }), []],
  ['nothing for other work', removal({ kind: 'thread.create', threadId: 't' }), []],
])('names %s', (_, op, rows) => {
  const records = { spaceId: 's1', hostId: 'local', folders: { f: stored }, threads: { t: listed } }
  expect([...removalsOf({ ...records, operations: { op } }).keys()]).toEqual(rows)
})
