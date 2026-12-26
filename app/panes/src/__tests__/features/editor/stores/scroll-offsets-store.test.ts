import { beforeEach, describe, expect, it } from 'vitest'
import { EDITOR_CONSTANTS } from '@/features/editor/lib/constants'
import { useScrollOffsetsStore } from '@/features/editor/stores/scroll-offsets-store'

const remember = (key: string, top: number) => useScrollOffsetsStore.getState().remember(key, top)
const offsetOf = (key: string) => useScrollOffsetsStore.getState().offsets.get(key)

beforeEach(() => useScrollOffsetsStore.setState({ offsets: new Map() }))

describe('useScrollOffsetsStore', () => {
  it('drops the least recently remembered offset beyond the limit', () => {
    const limit = EDITOR_CONSTANTS.MAX_POSITION_CACHE_SIZE
    for (let i = 0; i < limit; i++) remember(`k${i}`, i)
    remember('k0', 7)
    remember('extra', 1)
    expect(offsetOf('k0')).toBe(7)
    expect(offsetOf('k1')).toBeUndefined()
    expect(offsetOf('extra')).toBe(1)
  })
})
