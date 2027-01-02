import { useRootProperty } from '@/review/use-root-property'

const SMALLEST = 44
const LINE = 20

export function useFileHeaderHeight(): number {
  const scale = Number(useRootProperty('--app-ui-scale')) || 1
  return Math.max(SMALLEST, Math.ceil(LINE * scale))
}
