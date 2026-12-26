import { beforeEach, describe, expect, it, vi } from 'vitest'

const api = vi.hoisted(() => ({ open: vi.fn() }))
vi.mock('@/lib/browser/browser-bridge', () => ({ browserApi: api }))

import { ensureWebview } from '@/features/browser/lib/ensure-webview'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const RECT = { x: 1, y: 2, width: 3, height: 4 }

function openBrowser(url?: string): string {
  const { bufferActions } = windowPaneStore.getState()
  const id = bufferActions.openContent({ type: 'browser', workspaceId: 'ws-test' })
  if (url) bufferActions.setBrowserLocation(id, { url })
  return id
}

describe('ensureWebview', () => {
  beforeEach(() => {
    api.open.mockReset().mockResolvedValue(undefined)
    resetWindowPaneStoreForTests()
  })

  it.each([
    {
      name: 'opens the page once and shares the creation promise with later callers',
      run: () => {
        const id = openBrowser('https://a.test')
        const first = ensureWebview(id, RECT)
        expect(api.open).toHaveBeenCalledWith(id, 'https://a.test', RECT, 1, 'visible')
        expect(ensureWebview(id, RECT)).toBe(first)
        expect(api.open).toHaveBeenCalledTimes(1)
        expect(useWebviewRegistryStore.getState().get(id)).toBe(first)
        useWebviewRegistryStore.getState().unregister(id)
      },
    },
    {
      name: 'creates nothing for a tab without a page',
      run: () => {
        expect(ensureWebview(openBrowser(), RECT)).toBeUndefined()
        expect(api.open).not.toHaveBeenCalled()
      },
    },
    {
      name: 'creates nothing for a buffer that is not a browser',
      run: () => {
        expect(ensureWebview('missing', RECT)).toBeUndefined()
        expect(api.open).not.toHaveBeenCalled()
      },
    },
  ])('$name', ({ run }) => {
    run()
  })
})
