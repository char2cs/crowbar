import { beforeEach, describe, expect, it, vi } from 'vitest'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

function sent(channel: FakeChannel): Record<string, unknown>[] {
  return channel.post.mock.calls.map(([text]) => JSON.parse(text as string))
}

describe('page SDK', () => {
  let channel: FakeChannel
  let sdk: typeof import('@/sdk/page-api')

  beforeEach(async () => {
    vi.resetModules()
    channel = { post: vi.fn(), onmessage: null }
    win.crowbar = channel
    sdk = await import('@/sdk/page-api')
  })

  it('opens one of the extension tabs through the shell', () => {
    sdk.open('review', { path: 'a.go' })
    expect(sent(channel)).toEqual([
      { sdk: 1, kind: 'pane.open', typeId: 'review', params: { path: 'a.go' } },
    ])
  })

  it('answers a request with the shell response', async () => {
    const answer = sdk.request('git.status', { id: 1 })
    const [frame] = sent(channel)
    channel.onmessage?.(JSON.stringify({ kind: 'response', id: frame.id, result: 'ok' }))
    await expect(answer).resolves.toBe('ok')
  })

  it('relays the extension events it subscribed to', () => {
    const handler = vi.fn()
    sdk.events.on('git.review-changed', handler)
    channel.onmessage?.(
      JSON.stringify({ kind: 'extension.event', name: 'git.review-changed', payload: 7 }),
    )
    expect(handler).toHaveBeenCalledWith(7)
  })

  it('follows the panel context the shell sends', () => {
    const handler = vi.fn()
    expect(sdk.panel.context()).toEqual({})
    expect(sent(channel)).toContainEqual({ sdk: 1, kind: 'panel.context' })
    sdk.panel.onContextChange(handler)
    channel.onmessage?.(JSON.stringify({ kind: 'panel.context', threadId: 't1' }))
    channel.onmessage?.(JSON.stringify({ kind: 'panel.contextChange', folderId: 'f1' }))
    expect(handler).toHaveBeenNthCalledWith(1, { threadId: 't1', folderId: undefined })
    expect(sdk.panel.context()).toEqual({ threadId: undefined, folderId: 'f1' })
  })

  it('refuses to run outside the shell', () => {
    delete win.crowbar
    expect(() => sdk.open('review', {})).toThrow('not hosted')
  })
})
