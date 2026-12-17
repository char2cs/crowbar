import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const api = vi.hoisted(() => ({
  open: vi.fn(),
  setBounds: vi.fn(),
  park: vi.fn(),
  unpark: vi.fn(),
}))
vi.mock('@/lib/browser-bridge', () => ({ browserApi: api }))

import { useBrowserWebview } from '@/features/browser/hooks/use-browser-webview'
import { unregisterWebview } from '@/features/browser/lib/webview-registry'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'

vi.stubGlobal(
  'ResizeObserver',
  class {
    observe() {}
    unobserve() {}
    disconnect() {}
  },
)
vi.stubGlobal(
  'IntersectionObserver',
  class {
    observe() {}
    disconnect() {}
  },
)

function openBrowser(url: string): string {
  const { bufferActions } = windowPaneStore.getState()
  const id = bufferActions.openContent({ type: 'browser', workspaceId: 'ws-test' })
  bufferActions.setBrowserLocation(id, { url })
  return id
}

function placeholder() {
  return { current: document.body.appendChild(document.createElement('div')) }
}

describe('useBrowserWebview', () => {
  beforeEach(() => {
    Object.values(api).forEach((fn) => fn.mockReset().mockResolvedValue(undefined))
    resetWindowPaneStoreForTests()
  })

  it('opens the page when shown and parks it again when hidden', async () => {
    const bufferId = openBrowser('https://a.test')
    const placeholderRef = placeholder()
    const { rerender } = renderHook(
      ({ visible }) => useBrowserWebview({ bufferId, hasUrl: true, visible, placeholderRef }),
      { initialProps: { visible: true } },
    )
    expect(api.open).toHaveBeenCalledOnce()
    rerender({ visible: false })
    await vi.waitFor(() => expect(api.park).toHaveBeenCalledWith(bufferId))
    unregisterWebview(bufferId)
  })

  it('creates nothing while the tab has no url', () => {
    const bufferId = openBrowser('https://a.test')
    renderHook(() =>
      useBrowserWebview({ bufferId, hasUrl: false, visible: true, placeholderRef: placeholder() }),
    )
    expect(api.open).not.toHaveBeenCalled()
  })
})
