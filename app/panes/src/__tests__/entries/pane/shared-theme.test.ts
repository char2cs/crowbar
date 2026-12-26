import { describe, expect, it, vi } from 'vitest'
import { sharedTheme } from '@/entries/pane/shared-theme'
import type { ThemeTokens } from '@/sdk/theme/theme-tokens'

function shellThatSends(tokens: ThemeTokens, stop = () => undefined as void) {
  return { onTheme: (listener: (tokens: ThemeTokens) => void) => (listener(tokens), stop) }
}

describe('sharedTheme', () => {
  it('passes on the colours the app shares with the shell and no others', () => {
    const heard = vi.fn()

    sharedTheme(
      shellThatSends({ 'theme-type': 'dark', brand: '#98a86a', muted: '#a3a39e', radius: '10px' }),
    ).onTheme(heard)

    expect(heard.mock.calls).toEqual([[{ 'theme-type': 'dark', brand: '#98a86a' }]])
  })

  it('stops listening to the shell', () => {
    const stop = vi.fn()

    sharedTheme(shellThatSends({}, stop)).onTheme(() => undefined)()

    expect(stop).toHaveBeenCalledOnce()
  })
})
