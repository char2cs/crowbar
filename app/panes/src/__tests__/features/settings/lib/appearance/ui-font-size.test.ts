import { describe, expect, it } from 'vitest'
import {
  formatUiFontSize,
  getUiFontScale,
  normalizeUiFontSize,
  UI_FONT_SIZE_DEFAULT,
  UI_FONT_SIZE_MAX,
  UI_FONT_SIZE_MIN,
} from '@/features/settings/lib/appearance/ui-font-size'

const SCALE_STEP = 2.5

describe('ui-font-size', () => {
  it.each([
    ['undefined', undefined, UI_FONT_SIZE_DEFAULT],
    ['null', null, UI_FONT_SIZE_DEFAULT],
    ['a string', 'invalid', UI_FONT_SIZE_DEFAULT],
    ['a value snapped to half pixels', 14.26, 14.5],
    ['a value below the range', 9.2, UI_FONT_SIZE_MIN],
    ['a value above the range', 99, UI_FONT_SIZE_MAX],
  ])('normalizes %s', (_name, input, expected) => {
    expect(normalizeUiFontSize(input)).toBe(expected)
  })

  it('formats values with two decimals', () => {
    expect(formatUiFontSize(14)).toBe('14.00')
  })

  it.each([
    [UI_FONT_SIZE_DEFAULT, 1],
    [
      UI_FONT_SIZE_DEFAULT + SCALE_STEP,
      Number(((UI_FONT_SIZE_DEFAULT + SCALE_STEP) / UI_FONT_SIZE_DEFAULT).toFixed(4)),
    ],
  ])('exposes a stable scale for %s', (size, scale) => {
    expect(getUiFontScale(size)).toBe(scale)
  })
})
