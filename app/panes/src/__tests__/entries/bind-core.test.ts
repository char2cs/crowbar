import { beforeEach, describe, expect, it, vi } from 'vitest'

const host = {
  id: 'devbox',
  name: 'Devbox',
  endpoint: 'devbox:3737',
  pairedFingerprint: 'f',
  clientId: 'c',
}

beforeEach(() => {
  vi.resetModules()
  localStorage.clear()
})

describe('bindCore', () => {
  it('gives core the paired hosts and tells it when one leaves', async () => {
    const { bindCore } = await import('@/entries/bind-core')
    const { hostDirectory } = await import('@/core/stream/host-directory')
    const { useHostConfigStore } = await import('@/features/hosts/host-config-store')
    bindCore()
    const removed = vi.fn()
    hostDirectory().onRemoved(removed)
    useHostConfigStore.getState().addHost(host)
    expect(hostDirectory().hosts()).toEqual([host])
    useHostConfigStore.getState().removeHost(host.id)
    expect(removed).toHaveBeenCalledWith(host.id)
  })

  it('writes the theme core applies into the startup appearance', async () => {
    const { bindCore } = await import('@/entries/bind-core')
    const { themeRegistry } = await import('@/extensions/theme-registry')
    const { readAppearanceBootstrapCache } =
      await import('@/features/settings/lib/appearance/appearance-bootstrap')
    bindCore()
    themeRegistry.applyTheme('frosted')
    expect(readAppearanceBootstrapCache()?.themeId).toBe('frosted')
  })
})
