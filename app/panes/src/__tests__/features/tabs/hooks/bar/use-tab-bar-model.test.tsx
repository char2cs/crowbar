import { act, renderHook } from '@testing-library/react'
import { createElement, type ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { useTabBarModel } from '@/features/tabs/hooks/bar/use-tab-bar-model'

vi.mock('@/components/ui/sidebar/sidebar-context', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/components/ui/sidebar/sidebar-context')>()
  return { ...actual, useSidebar: () => ({ open: true, toggleSidebar: () => {} }) }
})

const workspace = createWorkspaceStore('w1')
const wrapper = ({ children }: { children: ReactNode }) =>
  createElement(WorkspaceStoreContext.Provider, { value: workspace }, children)

function file(i: number, isPinned = false): EditorContent {
  return {
    id: `buf-${i}`,
    type: 'editor',
    authority: 'workspace',
    path: `/project/file-${i}.ts`,
    name: `file-${i}.ts`,
    isDirty: false,
    isVirtual: false,
    isPinned,
    workspaceId: 'w1',
  }
}

type PaneState = ReturnType<typeof windowPaneStore.getState>['panes'][string]

function paneShowing(
  pane: PaneState,
  buffers: EditorContent[],
  activeEditorTabId: string | null,
): PaneState {
  return { ...pane, editorTabIds: buffers.map((b) => b.id), activeEditorTabId }
}

function seed(buffers: EditorContent[], activeEditorTabId: string | null) {
  windowPaneStore.setState((s) => {
    s.buffers = buffers
    s.panes[ROOT_PANE_ID] = paneShowing(s.panes[ROOT_PANE_ID], buffers, activeEditorTabId)
    return s
  })
}

const model = (onTabClick?: (id: string) => void) =>
  renderHook(
    () => useTabBarModel({ paneId: ROOT_PANE_ID, wsId: 'w1', showChatTab: false, onTabClick }),
    {
      wrapper,
    },
  )

describe('useTabBarModel', () => {
  beforeEach(() => resetWindowPaneStoreForTests())

  it('lists pinned tabs first and keeps the rest in order', () => {
    seed([file(0), file(1, true), file(2), file(3, true)], 'buf-0')
    const { result } = model()
    expect(result.current.sortedBufferIds).toEqual(['buf-1', 'buf-3', 'buf-0', 'buf-2'])
  })

  it.each([
    ['an open tab', 'buf-1', 'buf-1'],
    ['a tab the pane does not show', 'buf-9', null],
    ['no tab', null, null],
  ])('reports %s as the active tab', (_, active, expected) => {
    seed([file(0), file(1)], active)
    expect(model().result.current.activeBufferId).toBe(expected)
  })

  it('selecting a tab activates it, announces it and reports it to the caller', () => {
    seed([file(0), file(1)], 'buf-0')
    const onTabClick = vi.fn()
    const { result } = model(onTabClick)
    act(() => result.current.handleTabSelect(file(1)))
    expect(onTabClick).toHaveBeenCalledWith('buf-1')
    expect(result.current.srAnnouncement).toBe('Switched to file-1.ts')
  })

  it('pins an unpinned tab and unpins a pinned one', () => {
    seed([file(0), file(1, true)], 'buf-0')
    const { result } = model()
    act(() => result.current.handleTabPin('buf-0'))
    act(() => result.current.handleTabPin('buf-1'))
    const pinned = windowPaneStore.getState().buffers.map((b) => b.isPinned)
    expect(pinned).toEqual([true, false])
  })
})
