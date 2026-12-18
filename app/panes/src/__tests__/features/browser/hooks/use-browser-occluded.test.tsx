import { act, renderHook as renderHookIn } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useBrowserOccluded } from '@/features/browser/hooks/use-browser-occluded'
import { useConsoleStore } from '@/features/console/stores/console-store'
import { useSidebarPeekStore } from '@/features/window/stores/layout/sidebar-peek-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

function renderHook<T>(callback: () => T) {
  const container = document.createElement('div')
  container.id = 'root'
  document.body.appendChild(container)
  return renderHookIn(callback, { container })
}

describe('useBrowserOccluded', () => {
  beforeEach(() => windowPaneStore.getState().paneActions.setActiveProject('p1'))

  afterEach(() => {
    useSidebarPeekStore.setState({ occupied: false })
    useConsoleStore.setState({ open: false, mode: 'push' })
    windowPaneStore.setState({ fullscreenPaneId: null })
  })

  it('is false while nothing covers the page', () => {
    expect(renderHook(() => useBrowserOccluded('p1')).result.current).toBe(false)
  })

  it.each([
    ['the sidebar peek card is shown', () => useSidebarPeekStore.setState({ occupied: true })],
    ['an overlay console is open', () => useConsoleStore.setState({ open: true, mode: 'overlay' })],
    ['another pane is fullscreen', () => windowPaneStore.setState({ fullscreenPaneId: 'p2' })],
  ])('is true when %s', (_case, cover) => {
    const { result } = renderHook(() => useBrowserOccluded('p1'))
    act(cover)
    expect(result.current).toBe(true)
  })

  it.each([
    ['its own pane is fullscreen', () => windowPaneStore.setState({ fullscreenPaneId: 'p1' })],
    ['a push console is open', () => useConsoleStore.setState({ open: true, mode: 'push' })],
  ])('stays false when %s', (_case, change) => {
    const { result } = renderHook(() => useBrowserOccluded('p1'))
    act(change)
    expect(result.current).toBe(false)
  })
})
