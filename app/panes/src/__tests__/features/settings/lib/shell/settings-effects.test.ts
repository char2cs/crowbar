import { beforeEach, describe, expect, it, vi } from 'vitest'

const bridge = vi.hoisted(() => ({
  setMacOSWindowAppearance: vi.fn(async (_themeType: string) => {}),
}))

vi.mock('@/lib/bridge/window-appearance', () => ({
  setMacOSWindowAppearance: bridge.setMacOSWindowAppearance,
}))

import { applySettingSideEffect } from '@/features/settings/lib/shell/settings-effects'
import { defaultSettings } from '@/features/settings/config/default-settings'
import type { Settings } from '@/features/settings/types/state/settings'

function applyTheme(theme: Settings['theme'], themeMode: Settings['themeMode'] = 'light'): void {
  const settings: Settings = { ...defaultSettings, theme, themeMode }
  applySettingSideEffect('theme', theme, () => settings)
}

const cachedAppearance = () =>
  JSON.parse(localStorage.getItem('crowbar.bootstrap.appearance.v2') ?? '{}')

describe('applyTheme with a persisted theme id the registry no longer knows', () => {
  beforeEach(() => {
    bridge.setMacOSWindowAppearance.mockClear()
    document.documentElement.classList.remove('dark')
    localStorage.clear()
  })

  it.each([
    ['a removed theme id', 'terra'],
    ['the removed zen theme', 'zen'],
  ])('resolves %s to the default light theme and caches it', async (_name, theme) => {
    applyTheme(theme)

    await vi.waitFor(() => expect(bridge.setMacOSWindowAppearance).toHaveBeenCalled())
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(bridge.setMacOSWindowAppearance.mock.calls.at(-1)?.[0]).toBe('light')
    expect(cachedAppearance()).toMatchObject({ themeId: 'crowbar', themeType: 'light' })
  })

  it('still tracks dark mode for a known theme', async () => {
    applyTheme('frosted', 'dark')

    await vi.waitFor(() => expect(bridge.setMacOSWindowAppearance).toHaveBeenCalled())
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(bridge.setMacOSWindowAppearance.mock.calls.at(-1)?.[0]).toBe('dark')
  })

  it.each(['light', 'dark'] as const)('reports %s to the macOS window', async (mode) => {
    applyTheme('frosted', mode)

    await vi.waitFor(() => expect(bridge.setMacOSWindowAppearance).toHaveBeenCalledWith(mode))
  })
})
