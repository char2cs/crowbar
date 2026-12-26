import { beforeEach, describe, expect, it, vi } from 'vitest'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

function sent(channel: FakeChannel): Record<string, unknown>[] {
  return channel.post.mock.calls.map(([text]) => JSON.parse(text as string))
}

describe('settings SDK', () => {
  let channel: FakeChannel

  beforeEach(async () => {
    vi.resetModules()
    channel = { post: vi.fn(), onmessage: null }
    win.crowbar = channel
  })

  it('reads the settings the shell sent and writes one back', async () => {
    const { settings } = await import('@/sdk/settings')
    const handler = vi.fn()
    expect(settings.get()).toEqual({})
    settings.onChange(handler)
    channel.onmessage?.(JSON.stringify({ kind: 'settings', version: 1, values: { a: 1 } }))
    expect(settings.get()).toEqual({ a: 1 })
    expect(handler).toHaveBeenCalledWith({ a: 1 })
    settings.set('a', 2)
    expect(sent(channel)).toContainEqual({
      sdk: 1,
      kind: 'settings.set',
      version: 1,
      key: 'a',
      value: 2,
    })
  })
})
