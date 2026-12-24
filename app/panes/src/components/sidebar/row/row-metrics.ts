import { createContext, use, type CSSProperties } from 'react'
import { ROW_INDENT_STEP } from '@/components/sidebar/workspace-row-base'

export interface RowMetrics {
  height: number
  titleSize: number
  glyph: number
  indent: number
  gap: number
  padX: number
  projectHeight: number
  projectTile: number
  projectTitleSize: number
}

export const TOUCH_ROW_METRICS: RowMetrics = {
  height: 40,
  titleSize: 16,
  glyph: 20,
  indent: 16,
  gap: 10,
  padX: 10,
  projectHeight: 56,
  projectTile: 36,
  projectTitleSize: 22,
}

export const RowMetricsContext = createContext<RowMetrics | null>(null)

export function useRowMetrics(): RowMetrics | null {
  return use(RowMetricsContext)
}

export function rowIndent(depth: number, metrics: RowMetrics | null): number {
  return depth * (metrics?.indent ?? ROW_INDENT_STEP)
}

export function scaledByUiFont(pixels: number): string {
  return `calc(${pixels}px * var(--app-ui-scale, 1))`
}

export function rowBoxStyle(metrics: RowMetrics | null): CSSProperties | undefined {
  if (!metrics) return undefined
  return {
    height: scaledByUiFont(metrics.height),
    fontSize: scaledByUiFont(metrics.titleSize),
    gap: metrics.gap,
    paddingInline: metrics.padX,
  }
}

export function rowGlyphStyle(metrics: RowMetrics | null): CSSProperties | undefined {
  return metrics ? { width: metrics.glyph, height: metrics.glyph } : undefined
}
