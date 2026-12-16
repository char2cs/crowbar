import { beforeEach, describe, expect, it } from 'vitest'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import { recordWorkspaceScope } from '@/lib/workspace-scope'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import {
  putEntities,
  resetEntities,
  seedProjects,
  workspaceDTO,
} from '@/__tests__/__fixtures__/sidebar-entities'
import { useWorkspaceScopeStore } from '@/lib/workspace-scope-store'

beforeEach(() => {
  resetEntities()
  putEntities('workspace', [workspaceDTO({ id: 'ws-feature', localPath: '/disk/worktrees/feat' })])
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  setActiveWorkspaceId('ws-in-view')
})

describe('workspaceRootPath', () => {
  it('returns the path of the workspace it is given', () => {
    expect(workspaceRootPath('ws-feature')).toBe('/disk/worktrees/feat')
  })

  it("maps a project's home workspace to the project's own path", () => {
    recordWorkspaceScope({ projectId: 'p1', repoId: '', wsId: 'ws-home' })
    seedProjects([{ id: 'p1', path: '/disk/project' }] as never)
    expect(workspaceRootPath('ws-home')).toBe('/disk/project')
  })

  it('returns undefined for a workspace without a path', () => {
    putEntities('workspace', [workspaceDTO({ id: 'ws-no-path' })])
    expect(workspaceRootPath('ws-no-path')).toBeUndefined()
  })

  it('returns undefined for an unknown workspace', () => {
    expect(workspaceRootPath('ws-unknown')).toBeUndefined()
  })
})
