import { afterEach, describe, expect, it } from 'vitest'
import { readThemeTokens } from '@/features/extension-page/frame/theme-tokens'

const root = document.documentElement

afterEach(() => {
  root.removeAttribute('style')
  root.classList.remove('dark')
})

describe('readThemeTokens', () => {
  it('sends the names the desktop sends, from the current theme', () => {
    root.style.setProperty('--success', '#4e7a36')
    root.style.setProperty('--radius', '0.625rem')
    const tokens = readThemeTokens()
    expect(Object.keys(tokens).sort()).toEqual(
      [
        'theme-type',
        'radius',
        'font',
        'primary',
        'primary-foreground',
        'secondary-foreground',
        'pane-background',
        'surface',
        'border',
        'positive',
        'negative',
        'warning',
        'neutral',
        'muted',
        'accent',
        'editor-selection',
        'brand',
      ].sort(),
    )
    expect(tokens).toMatchObject({ 'theme-type': 'light', radius: '0.625rem', positive: '#4e7a36' })
    root.classList.add('dark')
    expect(readThemeTokens()['theme-type']).toBe('dark')
  })
})
