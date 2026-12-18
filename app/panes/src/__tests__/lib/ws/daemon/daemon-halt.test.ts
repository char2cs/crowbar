import { describe, expect, it, vi } from 'vitest'
import { haltDaemon, onDaemonHalt } from '@/lib/ws/daemon/daemon-halt'

describe('daemon halt', () => {
  it('hands the halt message to the registered listener', () => {
    const listener = vi.fn()
    onDaemonHalt(listener)
    haltDaemon('layout 9 is newer')
    expect(listener).toHaveBeenCalledWith('layout 9 is newer')
  })

  it('replaces the previous listener', () => {
    const first = vi.fn()
    const second = vi.fn()
    onDaemonHalt(first)
    onDaemonHalt(second)
    haltDaemon('x')
    expect(first).not.toHaveBeenCalled()
    expect(second).toHaveBeenCalledWith('x')
  })
})
