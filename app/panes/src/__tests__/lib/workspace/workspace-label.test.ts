import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceLabel } from '@/lib/workspace/workspace-label'
import { putEntities, resetEntities, workspaceDTO } from '@/__tests__/__fixtures__/sidebar-entities'

beforeEach(() => {
  resetEntities()
  putEntities('workspace', [
    workspaceDTO({ id: 'ws-a', branch: 'feat/x', localPath: '/w/a' }),
    workspaceDTO({ id: 'ws-b', branch: '', localPath: '/w/b-tree/' }),
    workspaceDTO({ id: 'ws-c', branch: '', localPath: '' }),
  ])
})

describe('workspaceLabel', () => {
  it.each([
    ['ws-a', 'feat/x'],
    ['ws-b', 'b-tree'],
    ['ws-c', 'ws-c'],
    ['ws-gone', 'ws-gone'],
  ])('names %s as %s', (id, label) => {
    expect(workspaceLabel(id)).toBe(label)
  })
})
