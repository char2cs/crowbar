import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { renderHook } from '@testing-library/react'
import { ROW_INDENT_STEP } from '@/components/sidebar/workspace-row-base'
import {
  RowMetricsContext,
  TOUCH_ROW_METRICS,
  rowBoxStyle,
  rowGlyphStyle,
  rowIndent,
  useRowMetrics,
} from '@/components/sidebar/row/row-metrics'

describe('row metrics', () => {
  it.each([
    ['rowBoxStyle', rowBoxStyle],
    ['rowGlyphStyle', rowGlyphStyle],
  ])('%s leaves a desktop row unstyled', (_name, style) => {
    expect(style(null)).toBeUndefined()
  })

  it.each([
    ['desktop', null, ROW_INDENT_STEP],
    ['touch', TOUCH_ROW_METRICS, TOUCH_ROW_METRICS.indent],
  ])('indents a %s row by its own step per depth', (_name, metrics, step) => {
    expect(rowIndent(3, metrics)).toBe(3 * step)
  })

  it('sizes a touch row from its metrics, its title and height following the UI font size', () => {
    expect(rowBoxStyle(TOUCH_ROW_METRICS)).toEqual({
      height: 'calc(40px * var(--app-ui-scale, 1))',
      fontSize: 'calc(16px * var(--app-ui-scale, 1))',
      gap: TOUCH_ROW_METRICS.gap,
      paddingInline: TOUCH_ROW_METRICS.padX,
    })
    expect(rowGlyphStyle(TOUCH_ROW_METRICS)).toEqual({
      width: TOUCH_ROW_METRICS.glyph,
      height: TOUCH_ROW_METRICS.glyph,
    })
  })

  it.each([
    ['outside any provider', null],
    ['inside a touch provider', TOUCH_ROW_METRICS],
  ])('useRowMetrics reads %s', (_name, provided) => {
    const wrapper = ({ children }: { children: ReactNode }) => (
      <RowMetricsContext value={provided}>{children}</RowMetricsContext>
    )

    const { result } = renderHook(() => useRowMetrics(), { wrapper })

    expect(result.current).toBe(provided)
  })
})
