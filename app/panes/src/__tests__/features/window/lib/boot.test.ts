import { describe, it, expect, vi, beforeEach } from 'vitest'
import { hydrateCriticalStores } from '@/features/window/lib/boot'

const { hydrateWindowPaneLayout, placeRestoredPanesOnceSynced } = vi.hoisted(() => ({
  hydrateWindowPaneLayout: vi.fn().mockResolvedValue(undefined),
  placeRestoredPanesOnceSynced: vi.fn(),
}))
vi.mock('@/features/window/lib/hydrate', () => ({
  hydrateWindowPaneLayout,
  placeRestoredPanesOnceSynced,
}))

vi.mock('@/features/panes/lib/chat/shown-chat-feeds', () => ({
  holdShownChatFeeds: vi.fn().mockResolvedValue(undefined),
}))

describe('hydrateCriticalStores', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('arms placing restored chat members after the layout', async () => {
    const order: string[] = []
    hydrateWindowPaneLayout.mockImplementation(async () => order.push('layout'))
    placeRestoredPanesOnceSynced.mockImplementation(() => order.push('place'))

    await hydrateCriticalStores()

    expect(order).toEqual(['layout', 'place'])
  })

  it.each(['crowbar:settings:editorEngine', 'crowbar:kept-by-this-build'])(
    'retires only the storage earlier builds left behind: %s',
    async (key) => {
      localStorage.setItem(key, '"x"')

      await hydrateCriticalStores()

      expect(localStorage.getItem(key) === null).toBe(key.endsWith('editorEngine'))
    },
  )

  it('fails and places nothing when the layout cannot be read', async () => {
    const failure = new Error('IndexedDB unavailable')
    hydrateWindowPaneLayout.mockRejectedValueOnce(failure)

    await expect(hydrateCriticalStores()).rejects.toBe(failure)

    expect(placeRestoredPanesOnceSynced).not.toHaveBeenCalled()
  })
})
