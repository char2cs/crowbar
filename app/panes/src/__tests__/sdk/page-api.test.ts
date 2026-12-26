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

  function openFromPage(typeId: string, tabId: string, params: Record<string, string>) {
    window.history.replaceState(null, '', `?t=${typeId}&g=1`)
    sdk.open(tabId, params)
    window.history.replaceState(null, '', window.location.pathname)
  }

  it.each([
    ['review', { path: 'a.go' }, 'ext.git.review'],
    ['changes', {}, 'ext.git.changes'],
    ['ext.git.review', {}, 'ext.git.ext.git.review'],
  ])('opens %s as a tab of the page’s own extension', (tabId, params, typeId) => {
    openFromPage('ext.git.changes', tabId, params)
    expect(sent(channel)).toEqual([{ sdk: 1, kind: 'pane.open', typeId, params }])
  })

  it('answers a request with the shell response', async () => {
    const answer = sdk.request('git.status', { id: 1 })
    const [frame] = sent(channel)
    channel.onmessage?.(JSON.stringify({ kind: 'response', id: frame.id, result: 'ok' }))
    await expect(answer).resolves.toBe('ok')
  })

  it.each([
    ['?t=ext.git.discard&g=3', 'ext.git.discard'],
    ['?g=3', ''],
  ])('registers the page under the type id its URL %s names', (search, typeId) => {
    window.history.replaceState(null, '', search)
    sdk.page().register()
    window.history.replaceState(null, '', window.location.pathname)

    expect(sent(channel)).toEqual([
      { sdk: 1, kind: 'pane.register', typeId, sdkVersion: expect.any(String) },
    ])
  })

  it('refuses to run outside the shell', () => {
    delete win.crowbar
    expect(() => sdk.open('review', {})).toThrow('not hosted')
  })
})
