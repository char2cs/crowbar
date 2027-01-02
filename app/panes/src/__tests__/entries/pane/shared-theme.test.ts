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
      shellThatSends({ brand: '#98a86a', surface: '#253a4d', raised: '#324558', muted: '#a3a39e' }),
    ).onTheme(heard)

    expect(heard.mock.calls).toEqual([
      [{ brand: '#98a86a', surface: '#253a4d', raised: '#324558' }],
    ])
  })

  it('stops listening to the shell', () => {
    const stop = vi.fn()

    sharedTheme(shellThatSends({}, stop)).onTheme(() => undefined)()

    expect(stop).toHaveBeenCalledOnce()
  })
})
