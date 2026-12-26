import { beforeEach, describe, expect, it, vi } from 'vitest'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

describe('events SDK', () => {
  let channel: FakeChannel

  beforeEach(async () => {
    vi.resetModules()
    channel = { post: vi.fn(), onmessage: null }
    win.crowbar = channel
  })

  it('relays the extension events it subscribed to', async () => {
    const { events } = await import('@/sdk/events')
    const handler = vi.fn()
    events.on('git.review-changed', handler)
    channel.onmessage?.(
      JSON.stringify({ kind: 'extension.event', name: 'git.review-changed', payload: 7 }),
    )
    expect(handler).toHaveBeenCalledWith(7)
  })
})
