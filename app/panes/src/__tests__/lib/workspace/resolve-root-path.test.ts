import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { setActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import {
  putEntities,
  resetEntities,
  seedProjects,
  workspaceDTO,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

beforeEach(() => {
  resetEntities()
  putEntities('workspace', [workspaceDTO({ id: 'ws-feature', localPath: '/disk/worktrees/feat' })])
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  setActiveWorkspaceId('ws-in-view')
})

function seedHomeWorkspace() {
  recordWorkspaceScope({ projectId: 'p1', repoId: '', wsId: 'ws-home' })
  seedProjects([{ id: 'p1', root: '/disk/project', hostId: 'local' }] as never)
}

function seedPathlessWorkspace() {
  putEntities('workspace', [workspaceDTO({ id: 'ws-no-path' })])
}

describe('workspaceRootPath', () => {
  it.each([
    [
      'returns the path of the workspace it is given',
      () => {},
      'ws-feature',
      '/disk/worktrees/feat',
    ],
    [
      "maps a project's home workspace to the project's own path",
      seedHomeWorkspace,
      'ws-home',
      '/disk/project',
    ],
    [
      'returns undefined for a workspace without a path',
      seedPathlessWorkspace,
      'ws-no-path',
      undefined,
    ],
    ['returns undefined for an unknown workspace', () => {}, 'ws-unknown', undefined],
  ])('%s', (_name, seed, wsId, expected) => {
    seed()
    expect(workspaceRootPath(wsId)).toBe(expected)
  })
})
