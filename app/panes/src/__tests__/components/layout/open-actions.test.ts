import { beforeEach, describe, expect, it, vi } from 'vitest'

const { openChatInOwnPane } = vi.hoisted(() => ({ openChatInOwnPane: vi.fn() }))

vi.mock('@/components/sidebar/lib/pane-drop-actions', () => ({ openChatInOwnPane }))

import { openChatRoute, openHomeChat } from '@/components/layout/open-actions'
import type { NavigateFn } from '@/components/layout/navigate-fn'
import type { Repo } from '@/core/entities/repo-types'
import { setActiveWorkspaceId } from '@/features/workspace/stores/workspace-store-registry'
import { resetEntities } from '@/__tests__/__fixtures__/sidebar-entities'

const repo: Repo = {
  id: 'r1',
  projectId: 'p1',
  name: 'crowbar',
  avatarLabel: 'C',
  avatarColor: 'bg-indigo-700',
  defaultWorkspaceId: 'home-1',
  defaultBranch: 'main',
  workspaces: [],
  folders: [],
}

function navigateSpy() {
  return vi.fn(() => Promise.resolve()) as unknown as NavigateFn & ReturnType<typeof vi.fn>
}

beforeEach(() => {
  vi.clearAllMocks()
  resetEntities()
  setActiveWorkspaceId(null)
})

describe('openChatRoute', () => {
  it('refuses a workspace that belongs to no repo', () => {
    const navigate = navigateSpy()

    expect(openChatRoute([repo], 'c1', 'elsewhere', navigate)).toBe(false)
    expect(navigate).not.toHaveBeenCalled()
    expect(openChatInOwnPane).not.toHaveBeenCalled()
  })

  it('opens the chat in a pane without navigating when its workspace is active', () => {
    setActiveWorkspaceId('home-1')
    const navigate = navigateSpy()

    expect(openChatRoute([repo], 'c1', 'home-1', navigate)).toBe(true)
    expect(navigate).not.toHaveBeenCalled()
    expect(openChatInOwnPane).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'c1', workspaceId: 'home-1' }),
    )
  })

  it('navigates to the workspace first, then opens the chat in a pane', async () => {
    const navigate = navigateSpy()

    expect(openChatRoute([repo], 'c1', 'home-1', navigate)).toBe(true)

    await vi.waitFor(() => expect(openChatInOwnPane).toHaveBeenCalledTimes(1))
    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/$repoId/$wsId',
      params: { projectId: 'p1', repoId: 'r1', wsId: 'home-1' },
    })
  })
})

describe('openHomeChat', () => {
  it('navigates to the project home, then opens the chat in a pane', async () => {
    const navigate = navigateSpy()

    await openHomeChat('p1', 'home-1', 'c1', navigate)

    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/home',
      params: { projectId: 'p1' },
    })
    expect(openChatInOwnPane).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'c1', workspaceId: 'home-1' }),
    )
  })

  it('skips navigation when the home workspace is already active', async () => {
    setActiveWorkspaceId('home-1')
    const navigate = navigateSpy()

    await openHomeChat('p1', 'home-1', 'c1', navigate)

    expect(navigate).not.toHaveBeenCalled()
    expect(openChatInOwnPane).toHaveBeenCalledTimes(1)
  })
})
