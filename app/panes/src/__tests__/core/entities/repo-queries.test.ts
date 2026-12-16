import { describe, expect, it } from 'vitest'
import { isWorkspaceLockedInSidebar } from '@/core/entities/repo-queries'
import type { Repo } from '@/core/entities/repo-types'

function makeRepo(over: Partial<Repo> = {}): Repo {
  return {
    id: 'r1',
    name: 'crowbar',
    avatarLabel: 'C',
    avatarColor: 'bg-indigo-700',
    workspaces: [],
    ...over,
  }
}

describe('isWorkspaceLockedInSidebar', () => {
  it('reports a locked tree-row workspace', () => {
    const repos = [
      makeRepo({
        workspaces: [
          { id: 'ws-develop', branch: 'develop', status: 'locked', age: '' },
          { id: 'ws-feature', branch: 'feature/x', status: 'new', age: '' },
        ],
      }),
    ]
    expect(isWorkspaceLockedInSidebar(repos, 'ws-develop')).toBe(true)
    expect(isWorkspaceLockedInSidebar(repos, 'ws-feature')).toBe(false)
  })

  it('reports a locked default (main-worktree) workspace', () => {
    const repos = [
      makeRepo({
        defaultWorkspaceId: 'ws-default',
        defaultBranch: 'develop',
        defaultWorkspaceStatus: 'locked',
        workspaces: [{ id: 'ws-child', branch: 'feature/x', status: 'new', age: '' }],
      }),
    ]
    expect(isWorkspaceLockedInSidebar(repos, 'ws-default')).toBe(true)
  })

  it('reports an unlocked default workspace as unlocked', () => {
    const repos = [
      makeRepo({
        defaultWorkspaceId: 'ws-default',
        defaultBranch: 'main',
        defaultWorkspaceStatus: 'new',
      }),
    ]
    expect(isWorkspaceLockedInSidebar(repos, 'ws-default')).toBe(false)
  })

  it('is false for an unknown or null workspace id', () => {
    const repos = [
      makeRepo({
        defaultWorkspaceId: 'ws-default',
        defaultWorkspaceStatus: 'locked',
        workspaces: [{ id: 'ws-a', branch: 'a', status: 'locked', age: '' }],
      }),
    ]
    expect(isWorkspaceLockedInSidebar(repos, 'ws-unknown')).toBe(false)
    expect(isWorkspaceLockedInSidebar(repos, null)).toBe(false)
  })
})
