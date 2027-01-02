import { useMedia } from '@/use-media'
import type { DiffLayout } from './diff-layout'

const ROOM_FOR_ONE = '(pointer: coarse) and (max-width: 500px)'

interface ShownLayout {
  shown: DiffLayout
  choice?: DiffLayout
}

export function useShownLayout(chosen: DiffLayout): ShownLayout {
  const hasRoomForOne = useMedia(ROOM_FOR_ONE)
  if (hasRoomForOne) return { shown: 'unified' }
  return { shown: chosen, choice: chosen }
}
