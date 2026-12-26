import { describe, expect, it } from 'vitest'
import {
  DEFAULT_MONO_FONT_FAMILY,
  DEFAULT_TERMINAL_FONT_FAMILY,
} from '@/features/settings/config/typography-defaults'

describe('typography defaults', () => {
  it.each([
    ['editor', DEFAULT_MONO_FONT_FAMILY],
    ['terminal', DEFAULT_TERMINAL_FONT_FAMILY],
  ])(
    'bundles Geist Mono Variable as the default %s font and never JetBrains Mono',
    (_name, font) => {
      expect(font).toBe('Geist Mono Variable')
      expect(font).not.toMatch(/jetbrains/i)
    },
  )
})
