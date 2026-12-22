import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const api = vi.hoisted(() => ({
  open: vi.fn(),
  setBounds: vi.fn(),
  park: vi.fn(),
  unpark: vi.fn(),
}))
vi.mock('@/lib/browser/browser-bridge', () => ({ browserApi: api }))

import { useBrowserWebview } from '@/features/browser/hooks/use-browser-webview'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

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

  function mountThenHide({ hasUrl }: { hasUrl: boolean }) {
    const bufferId = openBrowser('https://a.test')
    const placeholderRef = placeholder()
    const view = renderHook(
      ({ visible }) => useBrowserWebview({ bufferId, hasUrl, visible, placeholderRef }),
      { initialProps: { visible: true } },
    )
    view.rerender({ visible: false })
    return bufferId
  }

  it('opens the page when shown and parks it again when hidden', async () => {
    const bufferId = mountThenHide({ hasUrl: true })
    expect(api.open).toHaveBeenCalledTimes(1)
    await vi.waitFor(() => expect(api.park).toHaveBeenCalledWith(bufferId))
    useWebviewRegistryStore.getState().unregister(bufferId)
  })

  it('creates nothing and parks nothing while the tab has no url', () => {
    mountThenHide({ hasUrl: false })
    expect(api.open).not.toHaveBeenCalled()
    expect(api.park).not.toHaveBeenCalled()
  })
})
