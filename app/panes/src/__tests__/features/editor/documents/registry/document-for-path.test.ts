import { beforeEach, describe, expect, it } from 'vitest'
import { documentForPath } from '@/features/editor/documents/registry/document-for-path'
import { workspaceRef } from '@/lib/api/document/documents'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'
import { seedRepos, type Repo } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

function workspaceOn(hostId: string) {
  resetHostWorld()
  if (hostId !== 'local') pairRemoteHost(hostId)
  loadProjects(projectOn('p1', hostId))
  if (hostId !== 'local') return
  seedRepos([
    {
      id: 'r1',
      defaultWorkspaceId: 'ws1',
      localPath: '/disk/repo',
      workspaces: [{ id: 'ws1', branch: 'ws1', localPath: '/disk/ws1' }],
    } as unknown as Repo,
  ])
}

beforeEach(() => {
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
  recordWorkspaceScope({ projectId: 'p1', repoId: '', wsId: 'home' })
})

describe('documentForPath', () => {
  it.each([
    ['a path with no workspace', 'local', '/etc/hosts', undefined, { absolutePath: '/etc/hosts' }],
    [
      'a path inside the workspace',
      'local',
      '/disk/ws1/src/a.ts',
      'ws1',
      workspaceRef('ws1', 'src/a.ts'),
    ],
    ['the workspace root itself', 'local', '/disk/ws1/', 'ws1', { absolutePath: '/disk/ws1/' }],
    [
      'a sibling sharing the root’s prefix',
      'local',
      '/disk/ws10/a.ts',
      'ws1',
      { absolutePath: '/disk/ws10/a.ts' },
    ],
    [
      'a path outside a local workspace',
      'local',
      '/etc/hosts',
      'ws1',
      { absolutePath: '/etc/hosts' },
    ],
    [
      'a path inside a remote project home',
      'host-1',
      '/work/p1/notes.md',
      'home',
      workspaceRef('home', 'notes.md'),
    ],
    ['a path outside a remote workspace', 'host-1', '/etc/hosts', 'ws1', null],
  ])('resolves %s on %s', (_name, hostId, path, wsId, doc) => {
    workspaceOn(hostId)

    expect(documentForPath(path, wsId)).toEqual(doc)
  })
})
