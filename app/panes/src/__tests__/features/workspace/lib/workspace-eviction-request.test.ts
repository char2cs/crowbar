import { describe, expect, it, vi } from 'vitest'
import {
  requestWorkspaceEviction,
  subscribeWorkspaceEviction,
} from '@/features/workspace/lib/workspace-eviction-request'

describe('workspace eviction requests', () => {
  it('tells every subscriber which workspace to evict', () => {
    const first = vi.fn()
    const second = vi.fn()
    const stopFirst = subscribeWorkspaceEviction(first)
    const stopSecond = subscribeWorkspaceEviction(second)

    requestWorkspaceEviction('ws-a')

    expect(first).toHaveBeenCalledWith('ws-a')
    expect(second).toHaveBeenCalledWith('ws-a')
    stopFirst()
    stopSecond()
  })

  it('stops telling a subscriber once it unsubscribes', () => {
    const listener = vi.fn()
    subscribeWorkspaceEviction(listener)()

    requestWorkspaceEviction('ws-a')

    expect(listener).not.toHaveBeenCalled()
  })
})
