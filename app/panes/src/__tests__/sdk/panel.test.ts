import { beforeEach, describe, expect, it, vi } from 'vitest'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

function sent(channel: FakeChannel): Record<string, unknown>[] {
  return channel.post.mock.calls.map(([text]) => JSON.parse(text as string))
}

describe('panel SDK', () => {
  let channel: FakeChannel

  beforeEach(async () => {
    vi.resetModules()
    channel = { post: vi.fn(), onmessage: null }
    win.crowbar = channel
  })

  it('follows the panel context the shell sends', async () => {
    const { panel } = await import('@/sdk/panel')
    const handler = vi.fn()
    expect(panel.context()).toEqual({})
    expect(sent(channel)).toContainEqual({ sdk: 1, kind: 'panel.context' })
    panel.onContextChange(handler)
    channel.onmessage?.(JSON.stringify({ kind: 'panel.context', threadId: 't1' }))
    channel.onmessage?.(JSON.stringify({ kind: 'panel.contextChange', folderId: 'f1' }))
    expect(handler).toHaveBeenNthCalledWith(1, { threadId: 't1', folderId: undefined })
    expect(panel.context()).toEqual({ threadId: undefined, folderId: 'f1' })
  })
})
