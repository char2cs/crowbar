import { useMedia } from '@/use-media'
import { useRootProperty } from '@/review/use-root-property'

const SMALLEST = 44
const LINE = 20
const LARGE_TEXT = 1.5
const TOUCHED = '(pointer: coarse)'

interface FileHeaderRoom {
  height: number
  rows: 1 | 2
}

export function useFileHeaderRoom(): FileHeaderRoom {
  const scale = Number(useRootProperty('--app-ui-scale')) || 1
  const touched = useMedia(TOUCHED)
  const rows = touched && scale >= LARGE_TEXT ? 2 : 1
  return { height: Math.max(SMALLEST, Math.ceil(rows * LINE * scale)), rows }
}
