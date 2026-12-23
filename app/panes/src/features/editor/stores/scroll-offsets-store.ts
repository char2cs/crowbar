import { create } from 'zustand'
import { EDITOR_CONSTANTS } from '@/features/editor/lib/constants'

interface ScrollOffsets {
  offsets: ReadonlyMap<string, number>
  remember: (key: string, scrollTop: number) => void
}

function withOffset(
  previous: ReadonlyMap<string, number>,
  key: string,
  scrollTop: number,
): ReadonlyMap<string, number> {
  const offsets = new Map(previous)
  offsets.delete(key)
  offsets.set(key, scrollTop)
  if (offsets.size <= EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE) return offsets
  const oldest = offsets.keys().next().value
  if (oldest !== undefined) offsets.delete(oldest)
  return offsets
}

export const useScrollOffsetsStore = create<ScrollOffsets>()((set) => ({
  offsets: new Map(),
  remember: (key, scrollTop) =>
    set((state) => ({ offsets: withOffset(state.offsets, key, scrollTop) })),
}))
