import { beforeEach, describe, expect, it } from 'vitest'
import { useSidebarPeekStore } from '@/features/window/stores/viewport/sidebar-peek-store'

describe('sidebar peek store', () => {
  beforeEach(() => {
    useSidebarPeekStore.setState({ occupied: false })
  })

  it.each([true, false])('setOccupied(%s) records the peek as occupied=%s', (occupied) => {
    useSidebarPeekStore.getState().setOccupied(occupied)
    expect(useSidebarPeekStore.getState().occupied).toBe(occupied)
  })
})
