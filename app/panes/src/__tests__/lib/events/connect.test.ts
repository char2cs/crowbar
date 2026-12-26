import '@/lib/transport/polyfill'
import { connectDaemonEvents } from '@/lib/events/connect'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

describe('connectDaemonEvents', () => {
  let disconnect: () => void

  beforeEach(() => {
    disconnect = connectDaemonEvents()
  })

  afterEach(() => {
    disconnect()
  })

  it('dispatches file-external-change CustomEvent on file:changed', () => {
    const handler = vi.fn()
    window.addEventListener('file-external-change', handler)
    window.__CROWBAR__.emit('file:changed', { workspaceId: 'ws-1', path: '/src/foo.ts' })
    expect(handler).toHaveBeenCalledOnce()
    const event = handler.mock.calls[0][0] as CustomEvent
    expect(event.detail).toMatchObject({ event_type: 'modify', path: '/src/foo.ts' })
    window.removeEventListener('file-external-change', handler)
  })
})
