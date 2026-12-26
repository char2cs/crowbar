import { afterEach, describe, expect, it } from 'vitest'
import {
  cacheFontsForBootstrap,
  readAppearanceBootstrapCache,
  writeAppearanceBootstrapCache,
  DEFAULT_APPEARANCE_BOOTSTRAP_CACHE,
} from '@/features/settings/lib/appearance/appearance-bootstrap'

const root = document.documentElement

afterEach(() => {
  root.classList.remove('dark')
  root.removeAttribute('style')
  localStorage.clear()
})

describe('cacheFontsForBootstrap', () => {
  it('applies and remembers the fonts without touching the shown appearance', () => {
    writeAppearanceBootstrapCache({ ...DEFAULT_APPEARANCE_BOOTSTRAP_CACHE, themeType: 'dark' })

    cacheFontsForBootstrap({ uiFontFamily: 'Inter' })

    expect(root.classList.contains('dark')).toBe(false)
    expect(root.style.getPropertyValue('--app-font-family')).toContain('"Inter"')
    expect(readAppearanceBootstrapCache()?.uiFontFamily).toBe('Inter')
    expect(readAppearanceBootstrapCache()?.themeType).toBe('dark')
  })
})
