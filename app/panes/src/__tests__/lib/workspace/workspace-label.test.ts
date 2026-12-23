import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceLabel } from '@/lib/workspace/workspace-label'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const inFolder = (thread: string, path: string) => {
  putEntities('folder', [folderRecord({ id: `f-${thread}`, path })])
  putEntities('thread', [threadRecord({ thread, folderId: `f-${thread}` })])
}

beforeEach(() => {
  resetEntities()
  inFolder('ws-a', '/w/a')
  inFolder('ws-b', '/w/b-tree/')
  inFolder('ws-c', '')
})

describe('workspaceLabel', () => {
  it.each([
    ['ws-a', 'a'],
    ['ws-b', 'b-tree'],
    ['ws-c', 'ws-c'],
    ['ws-gone', 'ws-gone'],
  ])('names %s as %s', (id, label) => {
    expect(workspaceLabel(id)).toBe(label)
  })
})
