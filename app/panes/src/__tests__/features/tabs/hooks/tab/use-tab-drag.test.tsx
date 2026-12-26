import { describe, it, expect, beforeEach } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import type { DragEndEvent, DragStartEvent } from '@dnd-kit/core'
import { useTabDrag } from '@/features/tabs/hooks/tab/use-tab-drag'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

function makeTab(id: string): EditorContent {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path: `src/${id}.ts`,
    name: `${id}.ts`,
    workspaceId: 'w1',
    isDirty: false,
    isVirtual: false,
  }
}

function openTab(paneId: string, id: string): EditorContent {
  const buffer = makeTab(id)
  windowPaneStore.setState((state) => {
    state.buffers.push(buffer as PaneContent)
    return state
  })
  windowPaneStore.getState().paneActions.addEditorTabToPane(paneId, buffer)
  return buffer
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
})

function setup() {
  const state = () => windowPaneStore.getState()

  const leftTab = openTab(ROOT_PANE_ID, 'left-tab')
  const rightPaneId = state().paneActions.splitPane(ROOT_PANE_ID, 'horizontal')!
  const rightTab = openTab(rightPaneId, 'right-tab')

  const reorderCalls: Array<[number, number]> = []

  const hook = renderHook(() =>
    useTabDrag({
      sortedBuffers: state().buffers.filter((b) => b.id === leftTab.id),
      onTabSelect: () => {},
      onTabClick: () => {},
      onReorderBuffers: (oldIndex, newIndex) => reorderCalls.push([oldIndex, newIndex]),
    }),
  )

  return { state, leftTabId: leftTab.id, rightPaneId, rightTabId: rightTab.id, reorderCalls, hook }
}

type DragHook = ReturnType<typeof setup>['hook']

function startDrag(hook: DragHook, id: string, point = 999) {
  act(() =>
    hook.result.current.handleDragStart({
      active: { id },
      activatorEvent: { clientX: point, clientY: point },
    } as unknown as DragStartEvent),
  )
}

function endDrag(hook: DragHook, id: string, overId: string | null) {
  act(() =>
    hook.result.current.handleDragEnd({
      active: { id, rect: { current: { initial: null, translated: null } } },
      over: overId ? { id: overId } : null,
    } as unknown as DragEndEvent),
  )
}

describe('useTabDrag — a tab can never leave its own pane via drag', () => {
  it('ending the drag over another pane leaves the tab exactly where it started', () => {
    const { state, leftTabId, rightPaneId, hook } = setup()

    startDrag(hook, leftTabId)
    endDrag(hook, leftTabId, null)

    expect(state().panes[ROOT_PANE_ID]?.editorTabIds).toContain(leftTabId)
    expect(state().panes[rightPaneId]?.editorTabIds ?? []).not.toContain(leftTabId)
  })

  it('clears the dragged-tab state on drag end without touching any other pane', () => {
    const { state, leftTabId, rightPaneId, rightTabId, hook } = setup()

    startDrag(hook, leftTabId)
    expect(hook.result.current.draggedBufferId).toBe(leftTabId)
    endDrag(hook, leftTabId, null)

    expect(hook.result.current.draggedBufferId).toBeNull()
    expect(state().panes[rightPaneId]?.editorTabIds).toEqual([rightTabId])
  })
})

describe('useTabDrag — reordering within a pane’s own tab bar still works', () => {
  it.each([
    [
      'reorders when dnd-kit resolves `over` to another tab in the SAME SortableContext',
      'tab-c',
      [[0, 2]],
    ],
    ['no-ops when the drag ends back over its own starting position', 'tab-a', []],
  ])('%s', (_name, overId, expected) => {
    const sortedBuffers = ['tab-a', 'tab-b', 'tab-c'].map((id) =>
      openTab(ROOT_PANE_ID, id),
    ) as PaneContent[]
    const reorderCalls: Array<[number, number]> = []
    const hook = renderHook(() =>
      useTabDrag({
        sortedBuffers,
        onTabSelect: () => {},
        onTabClick: () => {},
        onReorderBuffers: (oldIndex, newIndex) => reorderCalls.push([oldIndex, newIndex]),
      }),
    )

    startDrag(hook, 'tab-a', 10)
    endDrag(hook, 'tab-a', overId)

    expect(reorderCalls).toEqual(expected)
  })
})
