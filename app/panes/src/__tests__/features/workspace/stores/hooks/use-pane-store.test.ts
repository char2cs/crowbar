import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  useActivePaneId,
  useActiveViewId,
  useIsActivePane,
  usePaneById,
  useVisiblePaneCount,
} from '@/features/workspace/stores/hooks/use-pane-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const activePaneId = () => windowPaneStore.getState().activePaneId

beforeEach(() => {
  resetWindowPaneStoreForTests()
  useUIState.setState({ isBottomPaneVisible: false })
})

describe('pane store hooks', () => {
  it('reads the active pane id', () => {
    const { result } = renderHook(() => useActivePaneId())
    expect(result.current).toBe(activePaneId())
  })

  it.each([
    ['the active pane', () => activePaneId(), true],
    ['another pane', () => 'elsewhere', false],
  ])('useIsActivePane is %s', (_name, paneId, expected) => {
    const { result } = renderHook(() => useIsActivePane(paneId()))
    expect(result.current).toBe(expected)
  })

  it.each([
    ['an existing pane', () => activePaneId(), true],
    ['a missing pane', () => 'elsewhere', false],
  ])('usePaneById finds %s: %s', (_name, paneId, found) => {
    const { result } = renderHook(() => usePaneById(paneId()))
    expect(result.current !== null).toBe(found)
  })

  it('reads the active view id', () => {
    const { result } = renderHook(() => useActiveViewId())
    expect(result.current).toBe(windowPaneStore.getState().activeViewId)
  })

  it('counts visible panes and follows the bottom pane being shown', () => {
    const { result } = renderHook(() => useVisiblePaneCount())
    const hidden = result.current
    act(() => useUIState.setState({ isBottomPaneVisible: true }))
    expect(result.current).toBeGreaterThanOrEqual(hidden)
  })
})
