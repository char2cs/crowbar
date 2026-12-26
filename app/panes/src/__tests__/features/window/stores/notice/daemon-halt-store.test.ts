import { beforeEach, describe, expect, it } from 'vitest'
import { useDaemonHaltStore } from '@/features/window/stores/notice/daemon-halt-store'

beforeEach(() => {
  useDaemonHaltStore.getState().clear()
})

describe('daemon halt store', () => {
  it('starts without a halt', () => {
    expect(useDaemonHaltStore.getState().message).toBeNull()
  })

  it('keeps the reason of a halt until it is cleared', () => {
    useDaemonHaltStore.getState().halt('layout 9 is newer')
    expect(useDaemonHaltStore.getState().message).toBe('layout 9 is newer')

    useDaemonHaltStore.getState().clear()
    expect(useDaemonHaltStore.getState().message).toBeNull()
  })
})
