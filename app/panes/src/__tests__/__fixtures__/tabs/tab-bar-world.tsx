import { act, fireEvent, render, screen } from '@testing-library/react'
import { createElement, Profiler } from 'react'
import { expect } from 'vitest'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import TabBar from '@/features/tabs/components/bar/tab-bar'

const EDITOR_TYPE = 'editor'
const SOLE_TAB_ID = 'nt-1'
const FIVE_TAB_COUNT = 5
const MULTI_PANE_EDITOR_COUNT = 3
const DRAG_DISTANCE = 40
const DRAG_START = 10

export function makeEditorBuffer(i: number, overrides: Partial<EditorContent> = {}): EditorContent {
  return {
    id: `buf-${i}`,
    type: EDITOR_TYPE,
    authority: 'workspace',
    path: `/project/file-${i}.ts`,
    name: `file-${i}.ts`,
    isDirty: false,
    isVirtual: false,
    isPinned: false,
    isPreview: false,
    workspaceId: 'w1',
    ...overrides,
  }
}

export function mountBar(store: ReturnType<typeof createWorkspaceStore>, paneId = ROOT_PANE_ID) {
  return render(
    createElement(
      WorkspaceStoreContext.Provider,
      { value: store },
      createElement(TabBar, { paneId }),
    ),
  )
}

function makeUncloseableSoleTab(id: string): EditorContent {
  return {
    id,
    type: EDITOR_TYPE,
    authority: 'workspace',
    path: `/project/${id}.ts`,
    name: `${id}.ts`,
    isDirty: false,
    isVirtual: false,
    isPinned: false,
    isPreview: false,
    isUncloseable: true,
    workspaceId: 'w1',
  }
}

type PaneState = ReturnType<typeof windowPaneStore.getState>['panes'][string]

export function paneShowing(pane: PaneState, buffers: EditorContent[]): PaneState {
  return {
    ...pane,
    editorTabIds: buffers.map((b) => b.id),
    activeEditorTabId: buffers[0]?.id ?? null,
  }
}

export function setupStore(buffers: EditorContent[]) {
  const store = createWorkspaceStore('w1')
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((s) => {
    s.buffers = buffers
    s.panes[ROOT_PANE_ID] = paneShowing(s.panes[ROOT_PANE_ID], buffers)
    return s
  })
  return store
}

export function patchEditor(id: string, patch: Partial<EditorContent>) {
  windowPaneStore.setState((s) => {
    s.buffers = s.buffers.map((b) =>
      b.id === id && b.type === EDITOR_TYPE ? { ...b, ...patch } : b,
    )
    return s
  })
}

export function mountFiveTabs(overrides: Partial<Record<number, Partial<EditorContent>>> = {}) {
  const buffers = Array.from({ length: FIVE_TAB_COUNT }, (_, i) =>
    makeEditorBuffer(i, overrides[i]),
  )
  const store = setupStore(buffers)
  act(() => void mountBar(store))
}

export const previewState = (id: string) =>
  (windowPaneStore.getState().buffers.find((b) => b.id === id) as EditorContent).isPreview

export const activeTab = () => windowPaneStore.getState().panes[ROOT_PANE_ID]?.activeEditorTabId

export function createProfiledTabBar(store: ReturnType<typeof createWorkspaceStore>) {
  let commits = 0
  const onRender = () => void (commits += 1)
  const element = createElement(
    WorkspaceStoreContext.Provider,
    { value: store },
    createElement(
      Profiler,
      { id: 'tab-bar', onRender },
      createElement(TabBar, { paneId: ROOT_PANE_ID }),
    ),
  )
  return { element, commits: () => commits }
}

export function setupSoleTabStore() {
  const store = createWorkspaceStore('w1')
  const nt = makeUncloseableSoleTab(SOLE_TAB_ID)
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((s) => {
    s.buffers = [nt]
    s.panes[ROOT_PANE_ID] = paneShowing(s.panes[ROOT_PANE_ID], [nt])
    return s
  })
  return store
}

export function setupMultiPaneStore() {
  const store = createWorkspaceStore('w1')
  const editors = Array.from({ length: MULTI_PANE_EDITOR_COUNT }, (_, i) => makeEditorBuffer(i))
  const nt = makeUncloseableSoleTab(SOLE_TAB_ID)
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((s) => {
    s.buffers = [...editors, nt]
    s.panes[ROOT_PANE_ID] = paneShowing(s.panes[ROOT_PANE_ID], [nt])
    s.panes[BOTTOM_PANE_ID] = paneShowing(s.panes[BOTTOM_PANE_ID], editors)
    return s
  })
  return store
}

export function expectSoleTabSurvived() {
  expect(windowPaneStore.getState().buffers.some((b) => b.id === SOLE_TAB_ID)).toBe(true)
  expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).toContain(SOLE_TAB_ID)
}

export function setupTwoPaneStore(bufferOrder: 'root-first' | 'bottom-first' = 'root-first') {
  const store = createWorkspaceStore('w1')
  const rootBufs = [makeEditorBuffer(0), makeEditorBuffer(1)]
  const bottomBufs = [makeEditorBuffer(2), makeEditorBuffer(3)]
  resetWindowPaneStoreForTests()
  windowPaneStore.setState((s) => {
    s.buffers =
      bufferOrder === 'bottom-first' ? [...bottomBufs, ...rootBufs] : [...rootBufs, ...bottomBufs]
    s.panes[ROOT_PANE_ID] = paneShowing(s.panes[ROOT_PANE_ID], rootBufs)
    s.panes[BOTTOM_PANE_ID] = paneShowing(s.panes[BOTTOM_PANE_ID], bottomBufs)
    return s
  })
  return { store, rootBufs, bottomBufs }
}

export function chooseFromMenu(
  store: ReturnType<typeof createWorkspaceStore>,
  paneId: string,
  action: string,
) {
  act(() => void mountBar(store, paneId))
  act(() => void fireEvent.contextMenu(screen.getAllByRole('tab')[0]))
  act(() => void fireEvent.click(screen.getByText(action)))
}

export const remainingIds = () => windowPaneStore.getState().buffers.map((b) => b.id)

export function dragFirstTab() {
  const pointer = { pointerId: 1, isPrimary: true, button: 0, buttons: 1 }
  act(() => {
    fireEvent.pointerDown(screen.getAllByRole('tab')[0], {
      ...pointer,
      clientX: DRAG_START,
      clientY: DRAG_START,
    })
    fireEvent.pointerMove(document, { ...pointer, clientX: DRAG_DISTANCE, clientY: DRAG_START })
  })
  return () =>
    act(() => {
      fireEvent.pointerUp(document, {
        ...pointer,
        buttons: 0,
        clientX: DRAG_DISTANCE,
        clientY: DRAG_START,
      })
    })
}
