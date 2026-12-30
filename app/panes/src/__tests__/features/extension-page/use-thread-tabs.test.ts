import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { useThreadTabs } from '@/features/extension-page/use-thread-tabs'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { gitExtension, reviewTab } from '@/__tests__/__fixtures__/extension-page/git-extension'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const paneId = () => windowPaneStore.getState().activePaneId
const mount = () => renderHook(() => useThreadTabs(paneId(), 'ws-1'))
const declare = (...tabs: (typeof reviewTab)[]) =>
  act(() => extensionStore.getState().keepContributions('local', [gitExtension(tabs)]))

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  extensionStore.setState(extensionStore.getInitialState(), true)
  seedHomeTree('p1', { chats: [{ id: 'c1', repoId: '', title: 'Fix', order: 0 }] })
  windowPaneStore.getState().paneActions.openChat('c1', { projectId: 'p1', workspaceId: 'ws-1' })
})

describe('useThreadTabs', () => {
  it('lists a thread’s declared tabs with their title and icon, and no folder or own-thread tab', () => {
    const { result } = mount()
    expect(result.current.offered).toEqual([])
    declare(
      reviewTab,
      { ...reviewTab, id: 'board', when: ['folder'] },
      { ...reviewTab, id: 'step', when: ['folder', 'own-thread'] },
    )
    expect(result.current.offered).toEqual([
      { id: 'ext.git.review', title: 'Branch review', icon: 'GitPullRequest' },
    ])
    act(() => extensionStore.getState().keepContributions('local', []))
    expect(result.current.offered).toEqual([])
  })

  it.each([['draft-x'], ['gone']])('offers nothing to a pane showing %s', (chatId) => {
    declare(reviewTab)
    act(() => windowPaneStore.getState().paneActions.openChat(chatId, { projectId: 'p1' }))
    expect(mount().result.current.offered).toEqual([])
  })

  it('opens the picked tab, and nothing for one that is not offered', () => {
    declare(reviewTab)
    const { result } = mount()
    act(() => result.current.onOpenPage('ext.git.other'))
    expect(windowPaneStore.getState().buffers).toEqual([])
    act(() => result.current.onOpenPage('ext.git.review'))
    expect(windowPaneStore.getState().buffers[0]).toMatchObject({
      type: 'extensionPage',
      params: { threadId: 'c1' },
    })
  })
})
