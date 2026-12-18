import { describe, expect, it } from 'vitest'
import { initializeIconThemes } from '@/extensions/icon-themes/icon-theme-initializer'
import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'

describe('initializeIconThemes', () => {
  it.each([['classic'], ['material'], ['colorful-material'], ['compact'], ['minimal'], ['none']])(
    'registers the bundled %s theme',
    (id) => {
      initializeIconThemes()
      expect(iconThemeRegistry.getTheme(id)).toBeDefined()
      expect(iconThemeRegistry.getThemeSource(id)).toEqual({
        extensionId: 'builtin',
        isBundled: true,
      })
    },
  )
})
