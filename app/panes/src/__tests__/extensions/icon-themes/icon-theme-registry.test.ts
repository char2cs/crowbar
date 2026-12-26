import { describe, expect, it, vi } from 'vitest'
import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import type { IconThemeDefinition } from '@/extensions/icon-themes/icon-theme-definition'

function theme(id: string): IconThemeDefinition {
  return { id, name: id, getFileIcon: () => ({}) }
}

describe('iconThemeRegistry', () => {
  it.each([
    [{ extensionId: 'ext-a' }, 'ext-a'],
    [undefined, undefined],
  ])('registerTheme records source %j', (source, extensionId) => {
    iconThemeRegistry.registerTheme(theme('t-register'), source)
    expect(iconThemeRegistry.getThemeSource('t-register')?.extensionId).toBe(extensionId)
    expect(iconThemeRegistry.getIconTheme('t-register')?.id).toBe('t-register')
  })

  it('drops the source when a theme is re-registered without one', () => {
    iconThemeRegistry.registerTheme(theme('t-resource'), { extensionId: 'ext-a' })
    iconThemeRegistry.registerTheme(theme('t-resource'))
    expect(iconThemeRegistry.getThemeSource('t-resource')).toBeUndefined()
  })

  it.each([
    ['ext-owner', ['t-own-1', 't-own-2'], 1],
    ['ext-none', [], 0],
  ])('lists and clears the themes of %s', (extensionId, owned, notifications) => {
    iconThemeRegistry.registerTheme(theme('t-own-1'), { extensionId: 'ext-owner' })
    iconThemeRegistry.registerTheme(theme('t-own-2'), { extensionId: 'ext-owner' })
    expect(
      iconThemeRegistry
        .getThemesByExtension(extensionId)
        .map((t) => t.id)
        .sort(),
    ).toEqual(owned)

    const listener = vi.fn()
    const stop = iconThemeRegistry.onRegistryChange(listener)
    iconThemeRegistry.clearExtension(extensionId)
    stop()

    expect(listener).toHaveBeenCalledTimes(notifications)
    expect(iconThemeRegistry.getThemesByExtension(extensionId)).toEqual([])
  })

  it.each([
    ['t-bundle', true],
    ['t-missing', false],
  ])('markBundledTheme(%s) marks bundled=%s', (id, known) => {
    iconThemeRegistry.registerTheme(theme('t-bundle'), { extensionId: 'ext-a' })
    iconThemeRegistry.markBundledTheme(id)
    expect(iconThemeRegistry.getThemeSource(id)?.isBundled === true).toBe(known)
  })

  it('unregisterTheme removes the theme and bumps the version', () => {
    iconThemeRegistry.registerTheme(theme('t-gone'), { extensionId: 'ext-a' })
    const before = iconThemeRegistry.getVersion()
    iconThemeRegistry.unregisterTheme('t-gone')
    expect(iconThemeRegistry.getTheme('t-gone')).toBeUndefined()
    expect(iconThemeRegistry.getVersion()).toBeGreaterThan(before)
  })
})
