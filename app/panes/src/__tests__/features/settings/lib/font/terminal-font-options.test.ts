import { describe, expect, it } from 'vitest'
import { buildTerminalFontOptions } from '@/features/settings/lib/font/terminal-font-options'
import type { FontInfo } from '@/features/settings/stores/types/font-info'

const mono = (family: string): FontInfo => ({
  name: family,
  family,
  style: 'Regular',
  is_monospace: true,
})

const NERD = 'Hack Nerd Font'

describe('buildTerminalFontOptions', () => {
  it('lists installed nerd fonts first and labels them', () => {
    const options = buildTerminalFontOptions([mono('Menlo'), mono(NERD)], 'Menlo')

    expect(options).toEqual([
      { value: NERD, label: `${NERD} (Nerd Font)` },
      { value: 'Menlo', label: 'Menlo' },
    ])
  })

  it.each([
    ['a current font missing from the list', 'Berkeley', 'Berkeley (Custom)'],
    ['a current font in the list', 'Menlo', 'Menlo'],
    ['no current font', '', 'Menlo'],
  ])('handles %s', (_name, current, firstLabel) => {
    expect(buildTerminalFontOptions([mono('Menlo')], current)[0].label).toBe(firstLabel)
  })
})
