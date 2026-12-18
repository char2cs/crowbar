import { describe, expect, it } from 'vitest'
import {
  buildFontOptions,
  listFonts,
  withCustomFontOption,
} from '@/features/settings/lib/font/font-options'
import type { FontInfo } from '@/features/settings/stores/types/font-info'

const system = (family: string, isMonospace = false): FontInfo => ({
  name: family,
  family,
  style: 'Regular',
  is_monospace: isMonospace,
})

describe('font options', () => {
  it('lists bundled fonts first and drops those the system also has', () => {
    const { fonts, bundledCount } = listFonts({
      systemFonts: [system('Geist Variable'), system('Arial')],
      monospaceOnly: false,
    })

    expect(fonts.filter((f) => f.family === 'Geist Variable')).toHaveLength(1)
    expect(fonts.at(-1)?.family).toBe('Arial')
    expect(fonts.slice(0, bundledCount).map((f) => f.family)).not.toContain('Geist Variable')
  })

  it('keeps only monospace bundled fonts for a monospace list', () => {
    const { fonts } = listFonts({ systemFonts: [], monospaceOnly: true })

    expect(fonts.every((f) => f.is_monospace)).toBe(true)
  })

  it('labels bundled fonts only', () => {
    const options = buildFontOptions(
      listFonts({ systemFonts: [system('Arial')], monospaceOnly: true }),
    )

    expect(options.map((o) => o.label)).toEqual(['Geist Mono Variable (bundled)', 'Arial'])
  })

  it.each([
    ['a valid font missing from the list', true, 'Berkeley Mono', 'Berkeley Mono (custom)'],
    ['an invalid font', false, 'Berkeley Mono', undefined],
    ['a font already in the list', true, 'Arial', undefined],
  ])('handles %s', (_name, isValid, resolved, label) => {
    const base = [{ value: 'Arial', label: 'Arial' }]

    const options = withCustomFontOption(base, {
      isValid,
      value: resolved,
      resolvedValue: resolved,
      primaryValue: resolved,
    })

    expect(options[0].label).toBe(label ?? 'Arial')
  })
})
