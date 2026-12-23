import { act, render } from '@testing-library/react'
import { useStore } from 'zustand'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { ExtensionPageContent } from '@/features/extension-page/content/extension-page-content'
import { ExtensionPageSurfaces } from '@/features/extension-page/extension-page-surfaces'
import { pageSpec } from '@/features/extension-page/offered-tabs'
import { validateLoadedBuffers } from '@/features/panes/lib/layout/persisted-layout'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import {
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

const paneId = () => windowPaneStore.getState().activePaneId
const isPage = (b: { type: string }): b is ExtensionPageContent => b.type === 'extensionPage'
const pages = () => windowPaneStore.getState().buffers.filter(isPage)

function Surfaces({ showing }: { showing: boolean }) {
  const buffers = useStore(windowPaneStore, (s) => s.buffers)
  const activeId = useStore(windowPaneStore, (s) => s.panes[paneId()]?.activeEditorTabId ?? null)
  return (
    <ExtensionPageSurfaces
      pages={buffers.filter(isPage)}
      paneId={paneId()}
      activeId={activeId}
      showing={showing}
    />
  )
}

function open(threadId: string) {
  const offered = { extension: gitExtension(), tab: reviewTab }
  const spec = pageSpec(offered, { threadId, workspaceId: 'ws-1' })
  let id = ''
  act(() => {
    id = windowPaneStore.getState().bufferActions.openContent(spec, { paneId: paneId() })
  })
  return id
}

function mount() {
  const view = render(<Surfaces showing />)
  return { ...view, frames: () => [...view.container.querySelectorAll('iframe')] }
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  extensionStore.setState(extensionStore.getInitialState(), true)
  seedHomeTree('p1', {
    chats: ['t1', 't2', 't3', 't4'].map((id, order) => ({ id, repoId: '', title: id, order })),
  })
  extensionStore.getState().keepContributions('local', [gitExtension()])
})

describe('ExtensionPageSurfaces', () => {
  it('mounts the picked page with its thread and brings its saved state back', () => {
    open('t1')
    const first = mount()
    const page = pageOf(first.frames()[0])
    page.register()
    expect(page.sent()[0]).toMatchObject({ event: 'mount', params: { threadId: 't1' } })
    page.say({ kind: 'pane.setState', state: { view: 'files' } })
    page.say({ kind: 'pane.setTitle', title: 'Review of t1' })
    const [held] = pages()
    expect(held).toMatchObject({ name: 'Review of t1', state: { view: 'files' } })
    first.unmount()

    const restored = validateLoadedBuffers(
      { panes: windowPaneStore.getState().panes, buffers: pages() },
      { adoptInto: paneId() },
    )
    expect(restored.buffers).toEqual([held])

    const reloaded = pageOf(mount().frames()[0])
    reloaded.register()
    expect(reloaded.sent()[0]).toMatchObject({ event: 'mount', state: { view: 'files' } })
  })

  it('keeps one page per thread and tab', () => {
    const first = open('t1')
    expect(open('t1')).toBe(first)
    expect(open('t2')).not.toBe(first)
  })

  it.each([
    { then: ['t2', 't3'], kept: true },
    { then: ['t2', 't3', 't4'], kept: false },
  ])('keeps two hidden pages warm: the first is kept $kept', ({ then, kept }) => {
    open('t1')
    const view = mount()
    const [oldest] = view.frames()
    then.forEach(open)
    expect(view.frames()).toHaveLength(3)
    expect(view.frames().includes(oldest)).toBe(kept)
  })

  it('loads nothing while the IDE screen is away, and deactivates instead of dropping', () => {
    open('t1')
    const view = render(<Surfaces showing={false} />)
    expect(view.container.querySelector('iframe')).toBeNull()
    view.rerender(<Surfaces showing />)
    const frame = view.container.querySelector('iframe')!
    view.rerender(<Surfaces showing={false} />)
    expect(view.container.querySelector('iframe')).toBe(frame)
  })
})
