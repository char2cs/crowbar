import { beforeEach, describe, expect, it, vi } from 'vitest'

import { applySettingSideEffect } from '@/features/settings/lib/shell/settings-effects'
import { defaultSettings } from '@/features/settings/config/default-settings'
import type { Settings } from '@/features/settings/types/settings'

function applyTheme(theme: Settings['theme'], themeMode: Settings['themeMode'] = 'light'): void {
  const settings: Settings = { ...defaultSettings, theme, themeMode }
  applySettingSideEffect('theme', theme, () => settings)
}

const cachedAppearance = () =>
  JSON.parse(localStorage.getItem('crowbar.bootstrap.appearance.v2') ?? '{}')

describe('applyTheme with a persisted theme id the registry no longer knows', () => {
  beforeEach(() => {
    document.documentElement.classList.remove('dark')
    localStorage.clear()
  })

  it.each([
    ['a removed theme id', 'terra'],
    ['the removed zen theme', 'zen'],
  ])('resolves %s to the default light theme and caches it', async (_name, theme) => {
    applyTheme(theme)

    await vi.waitFor(() =>
      expect(cachedAppearance()).toMatchObject({ themeId: 'crowbar', themeType: 'light' }),
    )
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })

  it('still tracks dark mode for a known theme', async () => {
    applyTheme('frosted', 'dark')

    await vi.waitFor(() =>
      expect(cachedAppearance()).toMatchObject({ themeId: 'frosted', themeType: 'dark' }),
    )
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })
})
