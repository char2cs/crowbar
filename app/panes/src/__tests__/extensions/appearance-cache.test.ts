import { beforeEach, describe, expect, it, vi } from 'vitest'

beforeEach(() => vi.resetModules())

describe('appearance cache', () => {
  it('refuses a theme before an entry binds core', async () => {
    const { themeRegistry } = await import('@/extensions/theme-registry')
    expect(() => themeRegistry.applyTheme('frosted')).toThrow(
      'core is not bound: no appearance cache',
    )
  })

  it('gives the bound cache the theme that was applied', async () => {
    const { bindAppearanceCache } = await import('@/extensions/appearance-cache')
    const { themeRegistry } = await import('@/extensions/theme-registry')
    const adopt = vi.fn()
    bindAppearanceCache({ adopt })
    themeRegistry.applyTheme('frosted')
    expect(adopt).toHaveBeenCalledWith({ themeId: 'frosted', themeType: 'light' })
  })
})
