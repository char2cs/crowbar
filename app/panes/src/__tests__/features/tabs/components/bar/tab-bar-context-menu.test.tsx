import { fireEvent, render, screen } from '@testing-library/react'
import { createElement } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { TabBarContextMenu } from '@/features/tabs/components/bar/tab-bar-context-menu'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'

vi.mock('@/lib/host/host-resolve', () => ({ useWorkspaceIsLocal: () => true }))
vi.mock('@/features/file-explorer/file-tree-handlers', () => ({ revealInFolder: vi.fn() }))

function tab(id: string, extra: Partial<EditorContent> = {}): EditorContent {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path: `src/${id}.ts`,
    name: `${id}.ts`,
    workspaceId: 'w1',
    isDirty: false,
    isVirtual: false,
    ...extra,
  }
}

type PaneState = ReturnType<typeof windowPaneStore.getState>['panes'][string]

function paneShowing(pane: PaneState, tabs: EditorContent[]): PaneState {
  return { ...pane, editorTabIds: tabs.map((t) => t.id), activeEditorTabId: tabs[0].id }
}

function openTabs(...tabs: EditorContent[]) {
  windowPaneStore.setState((state) => {
    state.buffers = tabs
    state.panes[ROOT_PANE_ID] = paneShowing(state.panes[ROOT_PANE_ID], tabs)
    return state
  })
}

function renderMenu(target: EditorContent) {
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: createWorkspaceStore('w1') },
      <TabBarContextMenu
        menu={{ isOpen: true, position: { x: 0, y: 0 }, buffer: target }}
        paneId={ROOT_PANE_ID}
        wsId="w1"
        onClose={vi.fn()}
        onPin={vi.fn()}
        onCloseTab={vi.fn()}
      />,
    ),
  )
}

const openIds = () => windowPaneStore.getState().buffers.map((b) => b.id)

beforeEach(() => resetWindowPaneStoreForTests())
afterEach(() => vi.restoreAllMocks())

describe('TabBarContextMenu', () => {
  it.each([
    ['Close Others', ['b']],
    ['Close to Right', ['a', 'b']],
    ['Close All', []],
  ])('%s leaves %j open and spares pinned tabs', (label, remaining) => {
    const a = tab('a')
    const b = tab('b')
    const c = tab('c')
    const pinned = tab('p', { isPinned: true })
    openTabs(a, b, c, pinned)
    renderMenu(b)

    fireEvent.click(screen.getByText(label))

    expect(openIds().sort()).toEqual(['p', ...remaining].sort())
  })
})
