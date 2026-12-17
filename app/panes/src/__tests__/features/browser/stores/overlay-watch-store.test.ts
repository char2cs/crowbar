import { afterEach, describe, expect, it, vi } from 'vitest'
import { useOverlayWatchStore } from '@/features/browser/stores/overlay-watch-store'

const addChild = () => document.body.appendChild(document.createElement('div'))

describe('overlay watch store', () => {
  afterEach(() => {
    document.body.replaceChildren()
  })

  it('notifies every subscriber when the body gains a child', async () => {
    const first = vi.fn()
    const second = vi.fn()
    const stopFirst = useOverlayWatchStore.getState().subscribe(first)
    const stopSecond = useOverlayWatchStore.getState().subscribe(second)

    addChild()

    await vi.waitFor(() => {
      expect(first).toHaveBeenCalled()
      expect(second).toHaveBeenCalled()
    })
    stopFirst()
    stopSecond()
  })

  it('stops notifying an unsubscribed listener and releases the observer with the last one', async () => {
    const stays = vi.fn()
    const leaves = vi.fn()
    const stopStays = useOverlayWatchStore.getState().subscribe(stays)
    const stopLeaves = useOverlayWatchStore.getState().subscribe(leaves)

    stopLeaves()
    addChild()
    await vi.waitFor(() => expect(stays).toHaveBeenCalled())
    expect(leaves).not.toHaveBeenCalled()

    expect(useOverlayWatchStore.getState().observer).not.toBeNull()
    stopStays()
    expect(useOverlayWatchStore.getState().observer).toBeNull()
  })
})
