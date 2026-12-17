import { act, fireEvent, render, screen } from '@testing-library/react'
import { createElement, Profiler } from 'react'
import { expect } from 'vitest'
import { BOTTOM_PANE_ID, ROOT_PANE_ID } from '@/features/panes/constants/pane'
import type { EditorContent } from '@/features/panes/types/editor-content'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import TabBar from '@/features/tabs/components/tab-bar'

export function makeEditorBuffer(i: number, overrides: Partial<EditorContent> = {}): EditorContent {
  return {
    id: `buf-${i}`,
    type: 'editor',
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

export function makeSoleTab(id: string, isUncloseable = false): EditorContent {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path: `/project/${id}.ts`,
    name: `${id}.ts`,
    isDirty: false,
    isVirtual: false,
    isPinned: false,
    isPreview: false,
    isUncloseable,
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
    s.buffers = s.buffers.map((b) => (b.id === id && b.type === 'editor' ? { ...b, ...patch } : b))
    return s
  })
}

export function mountFiveTabs(overrides: Partial<Record<number, Partial<EditorContent>>> = {}) {
  const buffers = Array.from({ length: 5 }, (_, i) => makeEditorBuffer(i, overrides[i]))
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
  const nt = makeSoleTab('nt-1', true)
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
  const editors = [0, 1, 2].map((i) => makeEditorBuffer(i))
  const nt = makeSoleTab('nt-1', true)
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
  expect(windowPaneStore.getState().buffers.some((b) => b.id === 'nt-1')).toBe(true)
  expect(windowPaneStore.getState().panes[ROOT_PANE_ID]?.editorTabIds).toContain('nt-1')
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
    fireEvent.pointerDown(screen.getAllByRole('tab')[0], { ...pointer, clientX: 10, clientY: 10 })
    fireEvent.pointerMove(document, { ...pointer, clientX: 40, clientY: 10 })
  })
  return () =>
    act(() => {
      fireEvent.pointerUp(document, { ...pointer, buttons: 0, clientX: 40, clientY: 10 })
    })
}
