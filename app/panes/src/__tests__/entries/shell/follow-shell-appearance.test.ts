import { beforeEach, describe, expect, it, vi } from 'vitest'
import { followShellAppearance } from '@/entries/shell/follow-shell-appearance'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'

const updateSetting = vi.fn()

vi.mock('@/features/settings/stores/settings-store', () => ({
  useSettingsStore: { getState: () => ({ updateSetting }) },
}))

function shellThatSends(tokens: ThemeTokens) {
  return { onTheme: (listener: (tokens: ThemeTokens) => void) => (listener(tokens), () => {}) }
}

describe('followShellAppearance', () => {
  beforeEach(() => updateSetting.mockClear())

  it.each([
    ['the mode only', { 'theme-id': 'frosted', 'theme-type': 'light' }, [['themeMode', 'light']]],
    ['only the theme id', { 'theme-id': 'nord' }, []],
    ['an unknown mode is ignored', { 'theme-type': 'sepia' }, []],
    ['other tokens are ignored', { 'color-bg': '#fff' }, []],
  ])('%s', (_name, tokens, calls) => {
    followShellAppearance(shellThatSends(tokens))
    expect(updateSetting.mock.calls).toEqual(calls)
  })
})
