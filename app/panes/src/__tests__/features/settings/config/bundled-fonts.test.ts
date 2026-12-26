import { describe, expect, it } from 'vitest'
import { BUNDLED_FONTS } from '@/features/settings/config/bundled-fonts'
import { DEFAULT_MONO_FONT_FAMILY } from '@/features/settings/config/typography-defaults'

describe('bundled fonts', () => {
  it('ships the default editor font as a monospace family', () => {
    const font = BUNDLED_FONTS.find((f) => f.family === DEFAULT_MONO_FONT_FAMILY)

    expect(font?.is_monospace).toBe(true)
  })

  it('lists every family once', () => {
    const families = BUNDLED_FONTS.map((f) => f.family)

    expect(new Set(families).size).toBe(families.length)
  })
})
