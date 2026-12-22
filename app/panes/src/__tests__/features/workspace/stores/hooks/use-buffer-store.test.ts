import { describe, it, expect, beforeEach, vi } from 'vitest'
import { act, renderHook } from '@testing-library/react'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { BOTTOM_PANE_ID } from '@/features/panes/constants/pane'
import { useTerminalBufferCount } from '@/features/workspace/stores/hooks/use-buffer-store'
import { workspaceRef } from '@/lib/api/document/documents'

vi.mock('@/features/terminal/lib/session/kill-terminal-session', () => ({
  killTerminalSession: vi.fn(async () => {}),
}))
vi.mock('@/features/terminal/lib/session/terminal-reconnect-map', () => ({
  clearReconnect: vi.fn(),
  saveReconnect: vi.fn(),
  loadReconnect: vi.fn(() => null),
}))
vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const openTerminal = (sessionId: string) =>
  windowPaneStore
    .getState()
    .bufferActions.openContent(
      { type: 'terminal', sessionId, name: sessionId, workspaceId: 'w1' },
      { paneId: BOTTOM_PANE_ID },
    )

const openEditor = (name: string) =>
  windowPaneStore
    .getState()
    .bufferActions.openContent({ type: 'editor', doc: workspaceRef('w1', name), name })

function closeTerminal(bufferId: string) {
  windowPaneStore.getState().paneActions.removeEditorTabFromPane(BOTTOM_PANE_ID, bufferId)
  windowPaneStore.getState().bufferActions.closeBuffer(bufferId)
}

beforeEach(() => resetWindowPaneStoreForTests())

describe('useTerminalBufferCount', () => {
  it('counts the open terminal tabs and nothing else', () => {
    const { result } = renderHook(() => useTerminalBufferCount())
    expect(result.current).toBe(0)

    let first = ''
    act(() => {
      first = openTerminal('sess-1')
      openTerminal('sess-2')
      openEditor('a.ts')
    })
    expect(result.current).toBe(2)

    act(() => closeTerminal(first))
    expect(result.current).toBe(1)
  })
})
