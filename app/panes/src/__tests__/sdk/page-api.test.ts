import { beforeEach, describe, expect, it, vi } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

function sent(channel: FakeChannel): Record<string, unknown>[] {
  return channel.post.mock.calls.map(([text]) => JSON.parse(text as string))
}

type Page = typeof import('@/sdk/page-api')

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

describe('asking the shell to open something', () => {
  let shell: ReturnType<typeof hostedPage>
  let sdk: Page

  beforeEach(async () => {
    shell = hostedPage('ext.workflow.step')
    sdk = await import('@/sdk/page-api')
  })

  type Ask = (sdk: Page) => Promise<void>

  it.each<[string, Ask, object]>([
    [
      'a file in a folder',
      (s) => s.openFile('src/main.go'),
      { kind: 'shell.openFile', path: 'src/main.go' },
    ],
    [
      'a name with dots in it',
      (s) => s.openFile('a..b/.env'),
      { kind: 'shell.openFile', path: 'a..b/.env' },
    ],
    ['a row', (s) => s.openRow('f1'), { kind: 'shell.openRow', folderId: 'f1' }],
    ['a thread', (s) => s.openThread('t1'), { kind: 'shell.openThread', threadId: 't1' }],
    ['its settings', (s) => s.openSettings(), { kind: 'shell.openSettings' }],
    [
      'an https address',
      (s) => s.openLink('https://example.com/a?b=1'),
      { kind: 'shell.openExternal', url: 'https://example.com/a?b=1' },
    ],
    [
      'an address with a space',
      (s) => s.openLink('http://example.com/a b'),
      { kind: 'shell.openExternal', url: 'http://example.com/a%20b' },
    ],
    ['a new thread', (s) => s.newThread(), { kind: 'shell.newThread' }],
    [
      'a new thread under a row',
      (s) => s.newThread({ folderId: 'f1' }),
      { kind: 'shell.newThread', folderId: 'f1' },
    ],
    [
      'a new thread with its own flow',
      (s) => s.newThread({ flow: 'change' }),
      { kind: 'shell.newThread', flow: { ext: 'workflow', id: 'change' } },
    ],
    [
      'a new thread with text filled in',
      (s) => s.newThread({ text: 'exit 1\nat step 2' }),
      { kind: 'shell.newThread', text: 'exit 1\nat step 2' },
    ],
  ])('posts a frame for %s and resolves on the answer', async (_, ask, frame) => {
    const answered = ask(sdk)
    expect(shell.posted).toStrictEqual([{ sdk: 1, id: expect.any(Number), ...frame }])
    shell.answer({ result: null })
    await expect(answered).resolves.toBeUndefined()
  })

  it('rejects with the sentence the shell refused it with', async () => {
    const answered = sdk.openRow('gone')
    shell.answer({ error: { code: 'Rejected', message: 'No such row here.' } })
    await expect(answered).rejects.toThrow('No such row here.')
  })

  const path = "openFile takes a path below the Space's root, such as src/main.go."
  const link = 'openLink takes an http or https address of at most 2048 characters.'
  const object = 'newThread takes an object with folderId, flow and text.'
  const text = 'newThread takes text as text of at most 65536 bytes.'
  const wrong = (value: unknown) => value as never

  it.each<[string, Ask, string]>([
    ['no path', (s) => s.openFile(''), path],
    ['a blank path', (s) => s.openFile('  '), path],
    ['an absolute path', (s) => s.openFile('/etc/passwd'), path],
    ['a way out', (s) => s.openFile('../x'), path],
    ['a way out further in', (s) => s.openFile('a/../../x'), path],
    ['a path that is no text', (s) => s.openFile(wrong(7)), path],
    ['no row', (s) => s.openRow(''), 'openRow takes the id of a row.'],
    ['no thread', (s) => s.openThread(wrong(undefined)), 'openThread takes the id of a thread.'],
    ['no address', (s) => s.openLink(''), link],
    ['a local file', (s) => s.openLink('file:///etc/passwd'), link],
    ['a script', (s) => s.openLink('javascript:alert(1)'), link],
    ['a bare host', (s) => s.openLink('example.com'), link],
    ['an address too long to open', (s) => s.openLink(`https://a.test/${'x'.repeat(2048)}`), link],
    ['a request that is no object', (s) => s.newThread(wrong('f1')), object],
    ['a request that is null', (s) => s.newThread(wrong(null)), object],
    [
      'an empty row',
      (s) => s.newThread({ folderId: '' }),
      'newThread takes folderId as the id of a row.',
    ],
    [
      'an empty flow',
      (s) => s.newThread({ flow: '' }),
      'newThread takes flow as the id of one of your flows.',
    ],
    ['a text that is none', (s) => s.newThread({ text: wrong(7) }), text],
    ['a text too long', (s) => s.newThread({ text: 'é'.repeat(32_769) }), text],
  ])('refuses %s with a sentence and posts nothing', async (_, ask, message) => {
    await expect(ask(sdk)).rejects.toMatchObject({ code: 'InvalidParams', message })
    expect(shell.posted).toEqual([])
  })
})

let shell: ReturnType<typeof hostedPage>
let onParams: Page['onParams']
let page: Page['page']

type Sent = [event: string, params: Record<string, string>]

const send = ([event, params]: Sent) =>
  shell.deliver({ kind: 'lifecycle', event, paneId: 'p1', params, state: null })

describe('onParams', () => {
  beforeEach(async () => {
    shell = hostedPage('ext.workflow.step')
    ;({ onParams, page } = await import('@/sdk/page-api'))
  })

  it.each<[string, Sent[], Sent[], Record<string, string>[]]>([
    ['nothing of the first params', [], [['mount', { step: 'a' }]], []],
    ['other params', [['mount', { step: 'a' }]], [['activate', { step: 'b' }]], [{ step: 'b' }]],
    ['the same params again', [['mount', { step: 'a' }]], [['activate', { step: 'a' }]], []],
    [
      'a param taken away',
      [['mount', { step: 'a', run: '1' }]],
      [['activate', { step: 'a' }]],
      [{ step: 'a' }],
    ],
    [
      'params where there were none',
      [['mount', {}]],
      [['deactivate', { step: 'a' }]],
      [{ step: 'a' }],
    ],
    [
      'nothing of a pane put away',
      [['mount', { step: 'a' }]],
      [
        ['park', {}],
        ['destroy', {}],
        ['activate', { step: 'a' }],
      ],
      [],
    ],
    [
      'each change once',
      [['mount', { step: 'a' }]],
      [
        ['activate', { step: 'b' }],
        ['deactivate', { step: 'b' }],
        ['activate', { step: 'a' }],
      ],
      [{ step: 'b' }, { step: 'a' }],
    ],
  ])('tells %s', (_, before, after, told) => {
    page()
    before.forEach(send)
    const listener = vi.fn()
    onParams(listener)
    after.forEach(send)
    expect(listener.mock.calls.map(([params]) => params)).toEqual(told)
  })

  it('stops telling once unsubscribed', () => {
    const listener = vi.fn()
    const stop = onParams(listener)
    send(['mount', { step: 'a' }])
    stop()
    send(['activate', { step: 'b' }])
    expect(listener).not.toHaveBeenCalled()
  })
})
