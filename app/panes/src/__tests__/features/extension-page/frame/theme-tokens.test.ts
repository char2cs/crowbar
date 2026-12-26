import { afterEach, describe, expect, it } from 'vitest'
import { readThemeTokens } from '@/features/extension-page/frame/theme-tokens'

const root = document.documentElement

afterEach(() => {
  document.body.removeAttribute('style')
  root.removeAttribute('style')
  root.classList.remove('dark')
})

describe('readThemeTokens', () => {
  it('sends the names a page reads, from the current theme', () => {
    root.style.setProperty('--success', '#4e7a36')
    root.style.setProperty('--radius', '0.625rem')
    const tokens = readThemeTokens()
    expect(Object.keys(tokens).sort()).toEqual(
      [
        'theme-type',
        'radius',
        'font',
        'font-mono',
        'font-heading',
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
        'app-ui-scale',
      ].sort(),
    )
    expect(tokens).toMatchObject({ 'theme-type': 'light', radius: '0.625rem', positive: '#4e7a36' })
    root.classList.add('dark')
    expect(readThemeTokens()['theme-type']).toBe('dark')
  })

  it('sends the UI font scale a page sizes its text by', () => {
    expect(readThemeTokens()['app-ui-scale']).toBe('1')
    root.style.setProperty('--app-ui-scale', '1.6')
    expect(readThemeTokens()['app-ui-scale']).toBe('1.6')
  })

  it.each([
    ['CalSansUI, sans-serif', '"Cal Sans UI", sans-serif'],
    ['"CalSansUI", ui-sans-serif', '"Cal Sans UI", ui-sans-serif'],
    ['Inter, sans-serif', 'Inter, sans-serif'],
    ['CalSansUIExtra, sans-serif', 'CalSansUIExtra, sans-serif'],
  ])('sends the app’s own font %s under the SDK’s name for it', (computed, sent) => {
    document.body.style.fontFamily = computed
    expect(readThemeTokens().font).toBe(sent)
  })

  it.each([
    ['', '"Geist Mono", ui-monospace, monospace'],
    ['"Geist Mono Variable", ui-monospace, Menlo', '"Geist Mono", ui-monospace, Menlo'],
    ['"Fira Code", monospace', '"Fira Code", monospace'],
  ])('sends the fixed-width font for %s', (chosen, sent) => {
    root.style.setProperty('--editor-font-family', chosen)
    expect(readThemeTokens()['font-mono']).toBe(sent)
  })

  it.each([
    ['', '"Instrument Serif", serif'],
    ['"Instrument Serif", Georgia, serif', '"Instrument Serif", Georgia, serif'],
    ['"Lora", Georgia, serif', '"Lora", Georgia, serif'],
  ])('sends the heading font for %s', (chosen, sent) => {
    root.style.setProperty('--app-heading-font-family', chosen)
    expect(readThemeTokens()['font-heading']).toBe(sent)
  })
})
