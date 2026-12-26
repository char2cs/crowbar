import { describe, expect, it } from 'vitest'
import { SettingsSearchIndexCache } from '@/features/settings/lib/search/settings-search-index-cache'

describe('SettingsSearchIndexCache', () => {
  it('has no index until it is loaded, then serves the loaded index', async () => {
    const cache = new SettingsSearchIndexCache()
    expect(cache.peek()).toBeNull()

    const loaded = await cache.load()

    expect(loaded.length).toBeGreaterThan(0)
    expect(cache.peek()).toBe(loaded)
  })
})
