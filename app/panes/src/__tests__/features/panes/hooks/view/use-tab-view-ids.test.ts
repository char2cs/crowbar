import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useHasViewStrip, useTabViewIds } from '@/features/panes/hooks/view/use-tab-view-ids'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const paneActions = () => windowPaneStore.getState().paneActions
const setScope = (scope: 'all' | 'project') =>
  useSettingsStore.setState((state) => ({ settings: { ...state.settings, tabListScope: scope } }))

beforeEach(() => {
  resetWindowPaneStoreForTests()
  setScope('project')
})
afterEach(() => resetWindowPaneStoreForTests())

function openTwoProjectsOfChats() {
  paneActions().openChat('c1', { projectId: 'p1' })
  paneActions().openChat('c2', { projectId: 'p2' })
  paneActions().setActiveProject('p1')
}

describe('useTabViewIds', () => {
  it('lists only the active project’s views in project scope', () => {
    openTwoProjectsOfChats()
    const { result } = renderHook(() => useTabViewIds())
    expect(result.current).toHaveLength(1)
  })

  it('lists every view in all scope', () => {
    openTwoProjectsOfChats()
    setScope('all')
    const { result } = renderHook(() => useTabViewIds())
    expect(result.current).toEqual(windowPaneStore.getState().viewOrder)
  })

  it('is empty in project scope while no project is active', () => {
    paneActions().openChat('c1', { projectId: 'p1' })
    act(() => windowPaneStore.setState({ activeProjectId: null }))
    const { result } = renderHook(() => useTabViewIds())
    expect(result.current).toEqual([])
  })
})

describe('useHasViewStrip', () => {
  it.each([
    ['no view is open', 0, false],
    ['a view is open', 1, true],
  ])('is %s: %s', (_, chats, expected) => {
    paneActions().setActiveProject('p1')
    for (let i = 0; i < chats; i++) paneActions().openChat(`c${i}`, { projectId: 'p1' })
    const { result } = renderHook(() => useHasViewStrip())
    expect(result.current).toBe(expected)
  })
})
