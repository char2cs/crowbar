import { describe, expect, it } from 'vitest'
import {
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_UI_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'
import {
  getPrimaryFontFamily,
  normalizeConfiguredFontFamily,
  resolveAvailableFontFamily,
} from '@/features/settings/lib/font/font-family-resolution'

describe('font family resolution', () => {
  it('extracts the primary font family from a stack', () => {
    expect(getPrimaryFontFamily('"Geist Mono", Menlo, monospace')).toBe('Geist Mono')
  })

  it.each([
    ['Geist Mono', DEFAULT_MONO_FONT_FAMILY],
    ['Geist Sans', DEFAULT_UI_FONT_FAMILY],
  ])('preserves configured font name %s that may exist on the system', (name, fallback) => {
    expect(normalizeConfiguredFontFamily(name, fallback)).toBe(name)
  })

  it('falls back when the configured font is empty', () => {
    expect(normalizeConfiguredFontFamily('   ', DEFAULT_MONO_FONT_FAMILY)).toBe(
      DEFAULT_MONO_FONT_FAMILY,
    )
  })

  it('falls back when the requested font is unavailable', () => {
    expect(
      resolveAvailableFontFamily(
        '"Missing Mono", Menlo, monospace',
        DEFAULT_MONO_FONT_FAMILY,
        ['menlo', 'monaco'],
        [DEFAULT_MONO_FONT_FAMILY],
      ),
    ).toBe(DEFAULT_MONO_FONT_FAMILY)
  })

  it.each([
    ['Berkeley Mono', ['berkeley mono'], 'Berkeley Mono'],
    ['Geist Mono', ['geist mono'], 'Geist Mono'],
  ])('keeps %s when it exists on the system', (requested, available, expected) => {
    expect(resolveAvailableFontFamily(requested, DEFAULT_MONO_FONT_FAMILY, available)).toBe(
      expected,
    )
  })
})
