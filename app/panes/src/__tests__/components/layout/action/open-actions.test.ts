import { beforeEach, describe, expect, it, vi } from 'vitest'

const { openChatInOwnPane } = vi.hoisted(() => ({ openChatInOwnPane: vi.fn() }))
vi.mock('@/components/sidebar/drop/pane-drop-actions', () => ({ openChatInOwnPane }))
vi.mock('@/features/workspace/lib/home-workspace-resolver', () => ({
  getHomeWorkspaceId: (projectId: string) => (projectId === 'p1' ? 'ws-home' : undefined),
}))

import { openChatRoute } from '@/components/layout/action/open-actions'
import {
  chatEntity,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  vi.clearAllMocks()
  resetEntities()
  putEntities('chat', [chatEntity({ id: 'c-home', workspaceId: 'ws-home' })])
})

describe('openChatRoute', () => {
  it('navigates to the project home and opens a chat that has a home row', async () => {
    const navigate = vi.fn(async () => {})
    openChatRoute('c-home', navigate as never)
    await vi.waitFor(() => expect(openChatInOwnPane).toHaveBeenCalled())
    expect(navigate).toHaveBeenCalledWith({
      to: '/ide/$projectId/home',
      params: { projectId: 'p1' },
    })
  })

  it('does nothing for a chat with no home row', () => {
    const navigate = vi.fn()
    openChatRoute('c-unknown', navigate as never)
    expect(navigate).not.toHaveBeenCalled()
    expect(openChatInOwnPane).not.toHaveBeenCalled()
  })
})
