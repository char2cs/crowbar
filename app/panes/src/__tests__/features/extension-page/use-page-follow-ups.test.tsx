import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as homeActions from '@/components/layout/action/home-actions'
import * as openActions from '@/components/layout/action/open-actions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { usePageFollowUps } from '@/features/extension-page/use-page-follow-ups'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  actionAnswer,
  gitExtension,
  gitOwner,
} from '@/__tests__/__fixtures__/extension-page/git-extension'

const router = vi.hoisted(() => ({ navigate: vi.fn() }))
vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => router.navigate,
}))
vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const openThread = vi.spyOn(openActions, 'openHomeChat').mockResolvedValue()
const newThread = vi.spyOn(homeActions, 'handleCreateHomeThread').mockResolvedValue()
const fetched = vi.fn<typeof fetch>()

const opened = () =>
  windowPaneStore
    .getState()
    .buffers.flatMap((b) => (b.type === 'extensionPage' ? [[b.tabId, b.params]] : []))
const mount = () =>
  renderHook(() =>
    usePageFollowUps({
      owner: gitOwner,
      paneId: windowPaneStore.getState().activePaneId,
      workspaceId: 'w1',
    }),
  ).result.current

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  extensionStore.setState(extensionStore.getInitialState(), true)
  extensionStore.getState().keepContributions('local', [gitExtension()])
  useMobileScreenStore.setState({ screen: 'ide', filesOpen: false })
  useUIState.setState({ isSettingsOpen: false })
  fetched.mockReset()
  fetched.mockImplementation(() => actionAnswer())
  vi.stubGlobal('fetch', fetched)
  openThread.mockClear()
  newThread.mockClear()
})
afterEach(() => vi.unstubAllGlobals())

describe('usePageFollowUps', () => {
  it.each([
    [{ kind: 'open-thread', thread: 't2' }, openThread, ['s1', 's1', 't2']],
    [{ kind: 'open-new-thread', parent: '', mode: 'new' }, newThread, ['s1', 's1']],
  ])('follows %o to the chat screen', (then, followed, args) => {
    const follow = mount()
    act(() => follow.followUp(then))
    expect(followed).toHaveBeenCalledWith(...args, router.navigate)
    expect(useMobileScreenStore.getState().screen).toBe('chat')
  })

  it('follows an IDE tab with its params, keeping the thread its own', () => {
    const params = [
      { id: 'path', value: 'a.rs' },
      { id: 'threadId', value: 'other' },
    ]
    const follow = mount()
    act(() => follow.followUp({ kind: 'open-ide-tab', tab: 'log', params }))
    expect(opened()).toEqual([['log', { threadId: 't1', path: 'a.rs' }]])
  })

  it.each([
    [{ kind: 'show-panel', panel: 'changes' }],
    [{ kind: 'enter-folder', folder: 'f' }],
    [{ kind: 'open-ide-tab', tab: 'unknown' }],
    [null],
  ])('ignores %o', (then) => {
    const follow = mount()
    act(() => follow.followUp(then))
    expect(opened()).toEqual([])
    expect(useMobileScreenStore.getState().screen).toBe('ide')
  })

  it('runs a page’s command: its own tab, its settings, or its action', async () => {
    const follow = mount()
    act(() => follow.command('git.openLog'))
    expect(opened()).toEqual([['log', { threadId: 't1' }]])
    act(() => follow.command('settings.extensions.git'))
    expect(useUIState.getState().isSettingsOpen).toBe(true)
    fetched.mockImplementation(() => actionAnswer({ kind: 'open-thread', thread: 't2' }))
    act(() => follow.command('git.fetch'))
    await waitFor(() => expect(openThread).toHaveBeenCalledTimes(1))
    expect(JSON.parse(fetched.mock.calls[0][1]!.body as string)).toMatchObject({ id: 'git.fetch' })
  })

  it.each([['git.showChanges'], ['other.openLog'], ['settings.extensions.Git']])(
    'does nothing for %s',
    (name) => {
      const follow = mount()
      act(() => follow.command(name))
      expect(opened()).toEqual([])
      expect(fetched).not.toHaveBeenCalled()
      expect(useUIState.getState().isSettingsOpen).toBe(false)
    },
  )
})
