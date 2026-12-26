import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import {
  useActivePaneWorkspaceId,
  usePaneEditorWorkspaceIds,
  useViewWorkspaceIds,
} from '@/features/panes/hooks/view/use-chat-workspace-id'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

const editorTab = (id: string, wsId: string): EditorContent => ({
  id,
  type: 'editor',
  authority: 'workspace',
  name: id,
  path: id,
  workspaceId: wsId,
  isDirty: false,
  isVirtual: false,
})

const paneActions = () => windowPaneStore.getState().paneActions

afterEach(() => {
  cleanup()
  resetWindowPaneStoreForTests()
})

describe('useActivePaneWorkspaceId', () => {
  it('follows the focused pane’s recorded workspace, re-rendering only when it moves', () => {
    act(() => {
      paneActions().openChat('c1', { workspaceId: 'ws-a' })
      paneActions().dropChatOnPane('c2', windowPaneStore.getState().activePaneId, 'right', 'ws-a')
      paneActions().dropChatOnPane('c3', windowPaneStore.getState().activePaneId, 'right', 'ws-b')
    })
    let renders = 0
    const { result } = renderHook(() => {
      renders++
      return useActivePaneWorkspaceId()
    })
    expect(result.current).toBe('ws-b')
    const panes = Object.values(windowPaneStore.getState().panes)
    const paneOf = (chatId: string) => panes.find((p) => p.chatId === chatId)!.id

    act(() => paneActions().setActivePane(paneOf('c1')))
    expect(result.current).toBe('ws-a')
    const afterMove = renders
    act(() => paneActions().setActivePane(paneOf('c2')))
    expect(renders).toBe(afterMove)
  })
})

describe('useViewWorkspaceIds', () => {
  it('is empty with no views', () => {
    const { result } = renderHook(() => useViewWorkspaceIds())
    expect(result.current).toEqual([])
  })

  it.each([
    ['opened with', () => paneActions().openChat('c1', { workspaceId: 'ws-a' })],
    ['adopted as a background record', () => paneActions().adoptBackgroundChat('c1', 'p1', 'ws-a')],
  ])('includes the workspace a chat was %s', (_, addChat) => {
    const { result } = renderHook(() => useViewWorkspaceIds())
    act(addChat)
    expect(result.current).toEqual(['ws-a'])
  })

  it('drops a workspace the instant its last member closes', () => {
    act(() => paneActions().openChat('c1', { workspaceId: 'ws-a' }))
    const { result } = renderHook(() => useViewWorkspaceIds())
    expect(result.current).toEqual(['ws-a'])
    act(() => paneActions().closePane(windowPaneStore.getState().activePaneId))
    expect(result.current).toEqual([])
  })

  it('unions members across workspaces', () => {
    act(() => {
      paneActions().openChat('c1', { workspaceId: 'ws-a' })
      paneActions().openChat('c2', { workspaceId: 'ws-b' })
    })
    const { result } = renderHook(() => useViewWorkspaceIds())
    expect(result.current).toEqual(['ws-a', 'ws-b'])
  })

  it('does not re-render on a pane write that moves no workspace (a stream frame)', () => {
    act(() => paneActions().openChat('c1', { workspaceId: 'ws-a' }))
    let renders = 0
    renderHook(() => {
      renders++
      return useViewWorkspaceIds()
    })
    const before = renders
    act(() => streamRunnerFrames(20))
    expect(renders).toBe(before)
  })
})

function streamRunnerFrames(count: number) {
  for (let i = 0; i < count; i++) {
    paneActions().setPaneRunner(windowPaneStore.getState().activePaneId, `r-${i}`)
  }
}

function addEditorTabs(...tabs: ReturnType<typeof editorTab>[]) {
  windowPaneStore.setState((state) => ({ buffers: [...state.buffers, ...tabs] }))
}

function rootHoldsTabs(editorTabIds: string[]) {
  windowPaneStore.setState((state) => ({
    panes: { ...state.panes, [ROOT_PANE_ID]: { ...state.panes[ROOT_PANE_ID]!, editorTabIds } },
  }))
}

function seedEditorOnlyPane() {
  addEditorTabs(editorTab('tab-1', 'ws-a'))
  windowPaneStore.getState().paneActions.splitPane(ROOT_PANE_ID, 'horizontal', 'tab-1')
}

function seedTwoEditorPanes(): string {
  addEditorTabs(editorTab('tab-a', 'ws-a'), editorTab('tab-b', 'ws-b'))
  rootHoldsTabs(['tab-a', 'tab-b'])
  const { paneActions } = windowPaneStore.getState()
  const paneA = paneActions.splitPane(ROOT_PANE_ID, 'horizontal', 'tab-a') ?? ''
  paneActions.splitPane(ROOT_PANE_ID, 'vertical', 'tab-b')
  paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-a')
  paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-b')
  return paneA
}

describe('usePaneEditorWorkspaceIds', () => {
  it('names the workspace an editor-only pane (no chat) holds a file for', () => {
    act(seedEditorOnlyPane)

    const { result } = renderHook(() => usePaneEditorWorkspaceIds())

    expect(result.current).toEqual(['ws-a'])
  })

  it('unions across every pane and drops a workspace once its tab closes', () => {
    let paneA = ''
    act(() => void (paneA = seedTwoEditorPanes()))
    const { result, rerender } = renderHook(() => usePaneEditorWorkspaceIds())
    expect([...result.current].sort()).toEqual(['ws-a', 'ws-b'])

    act(() => windowPaneStore.getState().paneActions.removeEditorTabFromPane(paneA, 'tab-a'))
    rerender()

    expect(result.current).toEqual(['ws-b'])
  })

  it('answers empty when no pane holds any editor tab', () => {
    const { result } = renderHook(() => usePaneEditorWorkspaceIds())
    expect(result.current).toEqual([])
  })
})
