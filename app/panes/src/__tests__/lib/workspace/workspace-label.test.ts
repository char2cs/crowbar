import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceLabel } from '@/lib/workspace/workspace-label'
import {
  putEntities,
  resetEntities,
  workspaceDTO,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetEntities()
  putEntities('workspace', [
    workspaceDTO({ id: 'ws-a', localPath: '/w/a' }),
    workspaceDTO({ id: 'ws-b', localPath: '/w/b-tree/' }),
    workspaceDTO({ id: 'ws-c', localPath: '' }),
  ])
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
