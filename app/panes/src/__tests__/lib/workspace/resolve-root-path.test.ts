import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import {
  projectDTO,
  putEntities,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

beforeEach(() => {
  resetEntities()
  putEntities('folder', [folderRecord({ id: 'wt', path: '/disk/worktrees/feat' })])
  putEntities('thread', [threadRecord({ thread: 'ws-feature', folderId: 'wt' })])
  setActiveWorkspaceId('ws-in-view')
})

function seedSpaceRoot() {
  seedProjects([projectDTO({ id: 'p1', root: '/disk/project' })])
}

function seedPathlessThread() {
  putEntities('thread', [threadRecord({ thread: 'ws-no-path', spaceId: 'unlisted' })])
}

describe('workspaceRootPath', () => {
  it.each([
    [
      'returns the path of the folder a thread is filed in',
      () => {},
      'ws-feature',
      '/disk/worktrees/feat',
    ],
    ["maps a Space's root key to the Space's own root", seedSpaceRoot, 'p1', '/disk/project'],
    [
      'returns undefined for a workspace without a path',
      seedPathlessThread,
      'ws-no-path',
      undefined,
    ],
    ['returns undefined for an unknown workspace', () => {}, 'ws-unknown', undefined],
  ])('%s', (_name, seed, wsId, expected) => {
    seed()
    expect(workspaceRootPath(wsId)).toBe(expected)
  })
})
