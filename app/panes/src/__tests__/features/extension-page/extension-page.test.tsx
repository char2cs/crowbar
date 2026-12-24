import { act, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { newExtensionPage } from '@/features/extension-page/content/page-type'
import { ExtensionPage } from '@/features/extension-page/extension-page'
import { pageSpec } from '@/features/extension-page/offered-tabs'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
  putEntities,
  resetEntities,
  seedHomeTree,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  actionAnswer,
  gitExtension,
  pageOf,
  reviewTab,
} from '@/__tests__/__fixtures__/extension-page/git-extension'

vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  useNavigate: () => vi.fn(),
}))

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const content = newExtensionPage(
  pageSpec({ extension: gitExtension(), tab: reviewTab }, { threadId: 't1', workspaceId: 'w1' }),
  'b1',
)
const mount = () => render(<ExtensionPage content={content} paneId="p" active />)

beforeEach(() => {
  resetEntities()
  seedHomeTree('p1', { chats: [{ id: 't1', repoId: '', title: 't1', order: 0 }] })
  extensionStore.setState(extensionStore.getInitialState(), true)
  useUIState.setState({ isSettingsOpen: false })
  resetWindowPaneStoreForTests()
  useMobileScreenStore.setState(useMobileScreenStore.getInitialState(), true)
})

describe('ExtensionPage', () => {
  it('draws nothing until the host has said what it has, then frames the tab', () => {
    const { container } = mount()
    expect(container).toBeEmptyDOMElement()
    act(() => extensionStore.getState().keepContributions('local', [gitExtension()]))
    expect(screen.getByTitle('Branch review').getAttribute('src')).toContain(
      '/v1/ext/git/ui/index.html?t=ext.git.review',
    )
  })

  it('asks as the page naming only its thread, whose folder the daemon fills', async () => {
    const fetched = vi.fn<typeof fetch>(() => actionAnswer())
    vi.stubGlobal('fetch', fetched)
    putEntities('folder', [folderRecord({ id: 'f1', spaceId: 'p1', path: '/r' })])
    putEntities('thread', [threadRecord({ thread: 't1', spaceId: 'p1', folderId: 'f1' })])
    extensionStore.getState().keepContributions('local', [gitExtension()])
    mount()
    pageOf(screen.getByTitle<HTMLIFrameElement>('Branch review')).say({
      kind: 'request',
      id: 1,
      method: 'git.log',
    })
    await waitFor(() => expect(fetched).toHaveBeenCalled())
    const sent = JSON.parse(fetched.mock.calls[0][1]!.body as string) as object
    expect(sent).toMatchObject({ threadId: 't1' })
    expect(sent).not.toHaveProperty('folderId')
    vi.unstubAllGlobals()
  })

  it('opens its extension’s tab for its thread, moves it on, and shows it on a phone', () => {
    extensionStore.getState().keepContributions('local', [gitExtension()])
    windowPaneStore.getState().paneActions.openChat('t1', { projectId: 'p1', workspaceId: 'w1' })
    const paneId = windowPaneStore.getState().activePaneId
    render(<ExtensionPage content={content} paneId={paneId} active />)
    useMobileScreenStore.setState({ filesOpen: true })
    const page = pageOf(screen.getByTitle<HTMLIFrameElement>('Branch review'))
    for (const path of ['a.go', 'b.go']) {
      page.say({ kind: 'pane.open', typeId: 'ext.git.review', params: { path } })
      expect(windowPaneStore.getState().buffers).toEqual([
        expect.objectContaining({ type: 'extensionPage', params: { path, threadId: 't1' } }),
      ])
    }
    expect(useMobileScreenStore.getState()).toMatchObject({ screen: 'ide', filesOpen: false })
  })

  it.each(['ext.git.other', 'ext.other.review', 'core.editor'])(
    'refuses to open %s for a page',
    (typeId) => {
      extensionStore.getState().keepContributions('local', [gitExtension()])
      windowPaneStore.getState().paneActions.openChat('t1', { projectId: 'p1', workspaceId: 'w1' })
      mount()
      const page = pageOf(screen.getByTitle<HTMLIFrameElement>('Branch review'))
      page.say({ kind: 'pane.open', typeId, params: {} })
      expect(page.of('protocol.error')).toHaveLength(1)
      expect(windowPaneStore.getState().buffers).toEqual([])
      expect(useMobileScreenStore.getState().screen).toBe('chat')
    },
  )

  it.each([
    ['a switched-off extension', []],
    ['a tab no longer declared', [gitExtension([])]],
  ])('says %s is off and opens Settings', (_name, contributions) => {
    extensionStore.getState().keepContributions('local', contributions)
    const { container } = mount()
    expect(container.querySelector('iframe')).toBeNull()
    expect(screen.getByText('Git is off')).toBeInTheDocument()
    act(() => screen.getByRole('button', { name: 'Open Settings' }).click())
    expect(useUIState.getState()).toMatchObject({
      isSettingsOpen: true,
      settingsInitialTab: 'extensions',
    })
  })
})
