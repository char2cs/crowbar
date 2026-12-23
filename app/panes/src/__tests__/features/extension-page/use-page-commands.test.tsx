import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as homeActions from '@/components/layout/action/home-actions'
import * as openActions from '@/components/layout/action/open-actions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { usePageCommands } from '@/features/extension-page/use-page-commands'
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
    usePageCommands({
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

const run = (name: string) => {
  const command = mount()
  act(() => command(name))
}

const followed = async (then: unknown) => {
  fetched.mockImplementation(() => actionAnswer(then))
  run('git.fetch')
  await waitFor(() => expect(fetched).toHaveBeenCalledTimes(1))
}

describe('usePageCommands', () => {
  it('runs a command of its own as the user, so the daemon says what follows', async () => {
    await followed(undefined)
    expect(JSON.parse(fetched.mock.calls[0][1]!.body as string)).toMatchObject({
      id: 'git.fetch',
      origin: 'user',
    })
  })

  it.each([
    [{ kind: 'open-thread', thread: 't2' }, openThread, ['s1', 's1', 't2']],
    [{ kind: 'open-new-thread', parent: '', mode: 'new' }, newThread, ['s1', 's1']],
  ])('follows %o to the chat screen', async (then, opener, args) => {
    await followed(then)
    await waitFor(() => expect(opener).toHaveBeenCalledWith(...args, router.navigate))
    expect(useMobileScreenStore.getState().screen).toBe('chat')
  })

  it('follows an IDE tab with its params, keeping the thread its own', async () => {
    const params = [
      { id: 'path', value: 'a.rs' },
      { id: 'threadId', value: 'other' },
    ]
    await followed({ kind: 'open-ide-tab', tab: 'log', params })
    await waitFor(() => expect(opened()).toEqual([['log', { threadId: 't1', path: 'a.rs' }]]))
  })

  it.each([
    [{ kind: 'show-panel', panel: 'changes' }],
    [{ kind: 'enter-folder', folder: 'f' }],
    [{ kind: 'open-ide-tab', tab: 'unknown' }],
  ])('ignores %o', async (then) => {
    await followed(then)
    await act(async () => {})
    expect(opened()).toEqual([])
    expect(useMobileScreenStore.getState().screen).toBe('ide')
  })

  it.each([
    ['git.openLog', [['log', { threadId: 't1' }]], false],
    ['settings.extensions.git', [], true],
    ['git.showChanges', [], false],
    ['other.openLog', [], false],
    ['settings.extensions.Git', [], false],
  ])('takes %s where it names, posting nothing', (name, tabs, settings) => {
    run(name)
    expect(opened()).toEqual(tabs)
    expect(useUIState.getState().isSettingsOpen).toBe(settings)
    expect(fetched).not.toHaveBeenCalled()
  })
})
