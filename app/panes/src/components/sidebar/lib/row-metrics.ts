import { createContext, use } from 'react'

export interface RowMetrics {
  height: number
  titleSize: number
  subSize: number
  glyph: number
  hitTarget: number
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
  subSize: 12,
  glyph: 20,
  hitTarget: 44,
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
