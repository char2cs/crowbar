import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PaneChannel } from '@/sdk/pane/pane-channel'
import { PaneClient } from '@/sdk/pane/pane-client'
import { PaneRequestError } from '@/sdk/pane/pane-request-error'
import { REQUEST_TIMEOUT_MS } from '@/sdk/sdk-limits'

function fakeChannel() {
  const posted: Record<string, unknown>[] = []
  const channel: PaneChannel = {
    post: (text) => posted.push(JSON.parse(text) as Record<string, unknown>),
    onmessage: null,
  }
  const deliver = (frame: object) => channel.onmessage?.(JSON.stringify(frame))
  return { channel, posted, deliver }
}

let pane: ReturnType<typeof fakeChannel>
beforeEach(() => {
  pane = fakeChannel()
})

type Listen = (heard: (value: unknown) => void) => () => void
type FeedCase = [string, object, unknown, Listen, () => unknown]

function observeFeed([kind, body, , subscribe, read]: FeedCase) {
  const heard = vi.fn()
  const stop = subscribe(heard)
  pane.deliver({ sdk: 1, kind, ...body })
  const held = read()
  stop()
  pane.deliver({ sdk: 1, kind, ...body })
  return { heard: heard.mock.calls, held }
}

function feedsAs(cases: FeedCase[]) {
  return cases.map(([, , pushed]) => ({ heard: [[pushed]], held: pushed }))
}

describe('PaneClient in a dialog', () => {
  function mounted(paneId: string) {
    const client = new PaneClient(pane.channel, 'ext.git.discard')
    pane.deliver({ kind: 'lifecycle', event: 'mount', paneId, params: {}, state: null })
    return client
  }

  function press(init: KeyboardEventInit, claim = false) {
    const event = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init })
    if (claim) event.preventDefault()
    document.body.dispatchEvent(event)
  }

  const escape = { key: 'Escape' }

  it('closes without a result on an Escape the page left alone', () => {
    mounted('modal:git.discard')
    press(escape)
    expect(pane.posted).toEqual([{ sdk: 1, kind: 'modal.close' }])
  })

  it.each([true, false])('lets the page’s handler decide an Escape: %s', async (close) => {
    mounted('modal:git.discard').onDismissRequest(() => close)
    press(escape)
    await vi.waitFor(() =>
      expect(pane.posted.at(-1)).toEqual({ sdk: 1, kind: 'modal.dismissAnswer', close }),
    )
    expect(pane.posted).toHaveLength(2)
  })

  it.each([
    ['another key', 'modal:git.discard', { key: 'Enter' }, false],
    ['an Escape the page claimed', 'modal:git.discard', escape, true],
    ['an Escape of a composition', 'modal:git.discard', { ...escape, isComposing: true }, false],
    ['the key that ends one', 'modal:git.discard', { ...escape, keyCode: 229 }, false],
    ['an Escape in a tab', 'p1', escape, false],
    ['an Escape in a sidebar panel', 'sidebar:git.changes', escape, false],
  ])('asks for nothing on %s', (_name, paneId, init, claim) => {
    mounted(paneId)
    press(init, claim)
    expect(pane.posted).toEqual([])
  })
})

describe('PaneClient', () => {
  it.each([
    [
      'registers its pane type with the SDK version',
      (client: PaneClient) => client.register(),
      { kind: 'pane.register', typeId: 'core.chat', sdkVersion: '1.2' },
    ],
    [
      'sends the title cleaned for the shell tab',
      (client: PaneClient) => client.setTitle('  Fix the build\n'),
      { kind: 'pane.setTitle', title: 'Fix the build' },
    ],
    [
      're-keys the pane on new params',
      (client: PaneClient) => client.setParams({ threadId: 'c9' }),
      { kind: 'pane.setParams', params: { threadId: 'c9' } },
    ],
    [
      'saves state',
      (client: PaneClient) => client.setState({ scroll: 4 }),
      { kind: 'pane.setState', state: { scroll: 4 } },
    ],
    [
      'asks to move its window',
      (client: PaneClient) => client.moveWindow(),
      { kind: 'window.move' },
    ],
    [
      'asks to close its window',
      (client: PaneClient) => client.closeWindow(),
      { kind: 'window.close' },
    ],
    [
      'asks for a height',
      (client: PaneClient) => client.setHeight(420),
      { kind: 'pane.setHeight', height: 420 },
    ],
    [
      'reports unsaved work',
      (client: PaneClient) => client.markDirty(),
      { kind: 'pane.setDirty', dirty: true },
    ],
    [
      'reports no unsaved work',
      (client: PaneClient) => client.markClean(),
      { kind: 'pane.setDirty', dirty: false },
    ],
    [
      'opens a pane',
      (client: PaneClient) => client.open('core.files', { spaceId: 's1' }),
      { kind: 'pane.open', typeId: 'core.files', params: { spaceId: 's1' } },
    ],
    [
      'opens a file as the preview tab',
      (client: PaneClient) =>
        client.open('core.editor', {}, { file: 'src/pricing.ts', mode: 'preview' }),
      {
        kind: 'pane.open',
        typeId: 'core.editor',
        params: {},
        file: 'src/pricing.ts',
        mode: 'preview',
      },
    ],
    [
      'asks the shell to store a setting',
      (client: PaneClient) => client.setSetting('wordWrap', true),
      { kind: 'settings.set', version: 1, key: 'wordWrap', value: true },
    ],
    [
      'hands the shell the text its document view holds',
      (client: PaneClient) => client.editDocument('# Title\n', 2),
      { kind: 'document.edit', text: '# Title\n', revision: 2 },
    ],
    [
      'asks the shell for the source editor',
      (client: PaneClient) => client.showSource(),
      { kind: 'document.showSource' },
    ],
    [
      'asks the shell to save the document',
      (client: PaneClient) => client.saveDocument(),
      { kind: 'document.save' },
    ],
    [
      'runs a command',
      (client: PaneClient) => client.runCommand('workbench.settings'),
      { kind: 'command.run', command: 'workbench.settings' },
    ],
  ])('%s', (_name, act, frame) => {
    act(new PaneClient(pane.channel, 'core.chat'))
    expect(pane.posted).toEqual([{ sdk: 1, ...frame }])
  })

  it('hands lifecycle messages to its listeners until they stop', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    const stop = client.onLifecycle(heard)
    const mount = {
      sdk: 1,
      kind: 'lifecycle',
      paneId: 'p1',
      event: 'mount',
      params: { threadId: 't1' },
      state: null,
    }
    pane.deliver(mount)
    stop()
    pane.deliver({ ...mount, event: 'activate' })
    expect(heard).toHaveBeenCalledTimes(1)
    expect(heard.mock.calls[0]![0]).toMatchObject({ paneId: 'p1', event: 'mount' })
  })

  it('hands the shell save request to its listeners until they stop', () => {
    const client = new PaneClient(pane.channel, 'core.editor')
    const heard = vi.fn()
    const stop = client.onSave(heard)
    pane.deliver({ sdk: 1, kind: 'pane.save' })
    stop()
    pane.deliver({ sdk: 1, kind: 'pane.save' })
    expect(heard).toHaveBeenCalledTimes(1)
  })

  it('holds and announces what the shell pushes into each slot', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const chip = { extensionId: 'git', segments: [{ text: '+4', tone: 'positive', mono: true }] }
    const notice = { extensionId: 'git', text: 'Moved', tone: 'muted' }
    const footer = { extensionId: 'git', fields: [], submit: 'git.create' }
    const state = { waiting: ['git'], didNotAnswer: [] }
    const cases: FeedCase[] = [
      [
        'slot.thread-header.chips',
        { items: [chip] },
        [chip],
        (h) => client.onThreadChips(h),
        () => client.threadChips(),
      ],
      [
        'slot.thread.notices',
        { items: [notice] },
        [notice],
        (h) => client.onThreadNotices(h),
        () => client.threadNotices(),
      ],
      [
        'slot.new-thread.footer',
        { items: [footer] },
        [footer],
        (h) => client.onNewThreadFooters(h),
        () => client.newThreadFooters(),
      ],
      [
        'slot.new-thread.footer.state',
        state,
        state,
        (h) => client.onNewThreadFooterState(h),
        () => client.newThreadFooterState(),
      ],
    ]
    expect(cases.map(observeFeed)).toEqual(feedsAs(cases))
  })

  it('holds and announces the composer actions, attachment types and block renderers', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const action = { extensionId: 'draw', id: 'draw.new', label: 'New drawing', enabled: true }
    const attachment = {
      extensionId: 'draw',
      id: 'drawing',
      title: 'Drawing',
      mime: ['image/svg+xml'],
      open: 'draw.open',
    }
    const renderer = { extensionId: 'draw', lang: 'drawing', entry: 'ui/block.html' }
    const cases: FeedCase[] = [
      [
        'slot.composer.actions',
        { items: [action] },
        [action],
        (h) => client.onComposerActions(h),
        () => client.composerActionItems(),
      ],
      [
        'slot.attachment-types',
        { items: [attachment] },
        [attachment],
        (h) => client.onAttachmentTypes(h),
        () => client.attachmentTypeItems(),
      ],
      [
        'slot.block-renderers',
        { items: [renderer] },
        [renderer],
        (h) => client.onBlockRenderers(h),
        () => client.blockRendererItems(),
      ],
    ]
    expect(cases.map(observeFeed)).toEqual(feedsAs(cases))
  })

  it('forgets what was pushed for a thread after its listeners heard the park', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard: unknown[] = []
    client.onLifecycle(() => heard.push(client.threadChips()))
    pane.deliver({ sdk: 1, kind: 'slot.thread-header.chips', items: [{ extensionId: 'git' }] })
    pane.deliver({ kind: 'lifecycle', event: 'park', paneId: 'p1', params: {}, state: null })
    expect(heard).toEqual([[{ extensionId: 'git' }]])
    expect(client.threadChips()).toEqual([])
  })

  it('starts every slot empty', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    expect(client.threadChips()).toEqual([])
    expect(client.threadNotices()).toEqual([])
    expect(client.newThreadFooters()).toEqual([])
    expect(client.composerActionItems()).toEqual([])
    expect(client.attachmentTypeItems()).toEqual([])
    expect(client.blockRendererItems()).toEqual([])
    expect(client.newThreadFooterState()).toEqual({ waiting: [], didNotAnswer: [] })
  })

  it('asks the shell to run a slot action for its extension', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    client.slotAction('git', 'git.branch-out-retry', { branch: 'feat/x' })
    client.slotAction('git', 'git.openReview')
    expect(pane.posted).toEqual([
      {
        sdk: 1,
        kind: 'slot.action',
        extensionId: 'git',
        action: 'git.branch-out-retry',
        params: { branch: 'feat/x' },
      },
      { sdk: 1, kind: 'slot.action', extensionId: 'git', action: 'git.openReview', params: {} },
    ])
  })

  it('announces the blob of an attachment type the shell attaches to its composer', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    const stop = client.onComposerAttach(heard)
    pane.deliver({ sdk: 1, kind: 'slot.composer.attach', typeId: 'drawing', blobKey: 'blob-1' })
    stop()
    pane.deliver({ sdk: 1, kind: 'slot.composer.attach', typeId: 'drawing', blobKey: 'blob-2' })
    expect(heard.mock.calls).toEqual([[{ typeId: 'drawing', blobKey: 'blob-1' }]])
  })

  it('asks the shell to pull the new-thread footer again', () => {
    new PaneClient(pane.channel, 'core.chat').retryNewThreadFooter()
    expect(pane.posted).toEqual([{ sdk: 1, kind: 'slot.new-thread.footer.retry' }])
  })

  it('ignores a frame kind it does not know', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onSave(heard)
    expect(() => pane.deliver({ sdk: 1, kind: 'slot.from-the-future', items: [] })).not.toThrow()
    expect(heard).not.toHaveBeenCalled()
  })

  it('refuses state over the shell limit without sending it', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    expect(() => client.setState('x'.repeat(64 * 1024))).toThrow(RangeError)
    expect(pane.posted).toHaveLength(0)
  })

  it('resolves a request with the result of its response and rejects with the error', async () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const ok = client.request('ping', { n: 1 })
    const bad = client.request('boom')
    const [first, second] = pane.posted as { id: number; method: string }[]
    expect(first).toMatchObject({ kind: 'request', method: 'ping', params: { n: 1 } })
    pane.deliver({
      sdk: 1,
      kind: 'response',
      id: second!.id,
      error: { code: 'denied', message: 'no' },
    })
    pane.deliver({ sdk: 1, kind: 'response', id: first!.id, result: null })
    await expect(ok).resolves.toBeNull()
    await expect(bad).rejects.toMatchObject({ code: 'denied', message: 'no' })
    await expect(bad).rejects.toBeInstanceOf(PaneRequestError)
  })

  it('puts an answer that came in parts back together', async () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const ok = client.request('files')
    const bad = client.request('boom')
    const [first, second] = pane.posted as { id: number }[]
    const parts = [
      { id: first!.id, text: `{"id":${first!.id},"res`, last: false },
      { id: second!.id, text: `{"id":${second!.id},"error":{"code":"denied",`, last: false },
      { id: first!.id, text: 'ult":["a","é"', last: false },
      { id: second!.id, text: '"message":"no"}}', last: true },
      { id: first!.id, text: ']}', last: true },
    ]
    parts.forEach((part) => pane.deliver({ sdk: 1, kind: 'response.part', ...part }))
    await expect(ok).resolves.toEqual(['a', 'é'])
    await expect(bad).rejects.toMatchObject({ code: 'denied', message: 'no' })
  })

  it('subscribes once per event and unsubscribes with the id it subscribed under', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const a = vi.fn()
    const b = vi.fn()
    const stopA = client.subscribe('build.done', a)
    const stopB = client.subscribe('build.done', b)
    const id = (pane.posted[0] as { id: number }).id
    expect(pane.posted).toHaveLength(1)
    pane.deliver({
      sdk: 1,
      kind: 'extension.event',
      extensionId: 'x',
      name: 'build.done',
      payload: { ok: true },
    })
    expect(a).toHaveBeenCalledWith({ ok: true })
    expect(b).toHaveBeenCalledWith({ ok: true })
    stopA()
    expect(pane.posted).toHaveLength(1)
    stopB()
    expect(pane.posted[1]).toEqual({ sdk: 1, kind: 'unsubscribe', id })
  })

  it('rejects a request the shell never answers instead of hanging', async () => {
    vi.useFakeTimers()
    try {
      const client = new PaneClient(pane.channel, 'core.chat')
      const silent = client.request('ping')
      const settled = expect(silent).rejects.toMatchObject({ code: 'Timeout' })
      await vi.advanceTimersByTimeAsync(REQUEST_TIMEOUT_MS)
      await settled
      const { id } = pane.posted[0] as { id: number }
      pane.deliver({ sdk: 1, kind: 'response', id, result: 1 })
    } finally {
      vi.useRealTimers()
    }
  })

  it('reports a frame the shell refused without dropping the pane', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onLifecycle(heard)
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    pane.deliver({ sdk: 1, kind: 'protocol.error', message: 'frame too large' })
    expect(error).toHaveBeenCalledWith('crowbar: the shell refused a frame', 'frame too large')
    error.mockRestore()
  })

  it('hears the shell settings of the version it speaks and no other', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onSettings(heard)
    pane.deliver({ sdk: 1, kind: 'settings', version: 1, values: { wordWrap: true } })
    pane.deliver({ sdk: 1, kind: 'settings', version: 2, values: { wordWrap: false } })
    expect(heard.mock.calls).toEqual([[{ wordWrap: true }]])
  })

  it('commits a field that asks to be left when the shell is pressed outside the page', () => {
    new PaneClient(pane.channel, 'core.chat')
    const field = document.body.appendChild(document.createElement('input'))
    const composer = document.body.appendChild(document.createElement('input'))
    field.dataset.blurOnShellPress = ''
    const left = vi.fn()
    field.addEventListener('blur', left)
    composer.addEventListener('blur', left)

    composer.focus()
    pane.deliver({ sdk: 1, kind: 'shell.pressed' })
    expect(document.activeElement).toBe(composer)
    expect(left).not.toHaveBeenCalled()

    field.focus()
    left.mockClear()
    pane.deliver({ sdk: 1, kind: 'shell.pressed' })
    expect(left).toHaveBeenCalledOnce()

    field.remove()
    composer.remove()
  })

  it('hears the window’s chat zoom', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onChatZoom(heard)
    pane.deliver({ sdk: 1, kind: 'chat.zoom', percent: 120 })
    expect(heard.mock.calls).toEqual([[120]])
  })

  it('hears the room its window leaves its header', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onWindowHeader(heard)
    pane.deliver({ sdk: 1, kind: 'window.header', inset: 38, height: 42, close: false })
    expect(heard.mock.calls).toEqual([[{ inset: 38, height: 42, close: false }]])
  })

  it('hears that the shell changed the agents', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onAgentsChanged(heard)
    pane.deliver({ sdk: 1, kind: 'agents.changed' })
    expect(heard).toHaveBeenCalledOnce()
  })

  it('hears the hosts the shell paired', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onHosts(heard)
    const hosts = [{ id: 'h1', name: 'rigremote', endpoint: '127.0.0.1:4747' }]
    pane.deliver({ sdk: 1, kind: 'hosts', hosts })
    expect(heard.mock.calls).toEqual([[hosts]])
  })

  it('hears the text of the document the shell owns', () => {
    const client = new PaneClient(pane.channel, 'core.editor')
    const heard = vi.fn()
    client.onDocumentText(heard)
    pane.deliver({ sdk: 1, kind: 'document.text', text: '# Title\n', revision: 2 })
    expect(heard.mock.calls).toEqual([['# Title\n', 2]])
  })

  it('hears the files dropped on its page and where', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onFilesDropped(heard)
    pane.deliver({ sdk: 1, kind: 'files.dropped', paths: ['/tmp/a b.md'], x: 12.5, y: 40 })
    expect(heard.mock.calls).toEqual([[{ paths: ['/tmp/a b.md'], x: 12.5, y: 40 }]])
  })

  it.each<[string, object, unknown, (client: PaneClient) => Listen]>([
    ['theme', { tokens: { surface: '#111' } }, { surface: '#111' }, (c) => c.onTheme.bind(c)],
    ['breakpoints', { cleared: ['sm'] }, ['sm'], (c) => c.onBreakpoints.bind(c)],
    ['chat.zoom', { percent: 120 }, 120, (c) => c.onChatZoom.bind(c)],
    ['settings', { version: 1, values: { a: 1 } }, { a: 1 }, (c) => c.onSettings.bind(c)],
    ['hosts', { hosts: [] }, [], (c) => c.onHosts.bind(c)],
    ['panel.context', { threadId: 't1' }, { threadId: 't1' }, (c) => c.onPanelContext.bind(c)],
  ])('tells the last %s once to a listener that joins late', (kind, body, told, listen) => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const early = vi.fn()
    const late = vi.fn()
    listen(client)(early)
    pane.deliver({ sdk: 1, kind, ...body })
    listen(client)(late)
    expect(early.mock.calls).toEqual([[told]])
    expect(late.mock.calls).toEqual([[told]])
  })

  it.each<[string, object, (client: PaneClient) => (heard: () => void) => () => void]>([
    ['pane.save', {}, (c) => c.onSave.bind(c)],
    ['agents.changed', {}, (c) => c.onAgentsChanged.bind(c)],
    ['files.dropped', { paths: [], x: 0, y: 0 }, (c) => c.onFilesDropped.bind(c)],
  ])('does not replay the event %s to a listener that joins late', (kind, body, listen) => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const late = vi.fn()
    pane.deliver({ sdk: 1, kind, ...body })
    listen(client)(late)
    expect(late).not.toHaveBeenCalled()
  })

  it('tells a listener that joins while a value is being delivered only once', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const late = vi.fn()
    client.onChatZoom(() => client.onChatZoom(late))
    pane.deliver({ sdk: 1, kind: 'chat.zoom', percent: 120 })
    expect(late.mock.calls).toEqual([[120]])
  })

  it('gives the same empty settings and panel context until the shell sends one', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    expect(client.settings()).toBe(client.settings())
    expect(client.panelContext()).toBe(client.panelContext())
  })

  it('ignores text that is not a frame', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const heard = vi.fn()
    client.onLifecycle(heard)
    const error = vi.spyOn(console, 'error').mockImplementation(() => {})
    pane.channel.onmessage?.('not json')
    expect(heard).not.toHaveBeenCalled()
    expect(error).toHaveBeenCalled()
    error.mockRestore()
  })
})

describe('PaneClient around the page', () => {
  it('holds and announces what the shell draws, its surroundings and the visible height', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    const parts = ['header', 'models']
    const surroundings = {
      safeArea: { top: 0, left: 0, bottom: 34, right: 0 },
      traits: ['hardwareKeyboard'],
    }
    const visible = { height: 460, duration: 0.25, keyboard: true }
    const heard = vi.fn()
    client.onShellDraws(heard)
    pane.deliver({ sdk: 1, kind: 'shell.draws', parts })
    pane.deliver({ sdk: 1, kind: 'surroundings', ...surroundings })
    pane.deliver({ sdk: 1, kind: 'visible.height', ...visible })
    client.onSurroundings(heard)
    client.onVisibleHeight(heard)
    expect(heard.mock.calls).toEqual([[parts], [surroundings], [visible]])
  })

  it('says once that it follows the visible height, and only when it does', () => {
    const client = new PaneClient(pane.channel, 'core.chat')
    client.onSurroundings(vi.fn())
    expect(pane.posted).toEqual([])
    client.onVisibleHeight(vi.fn())
    client.onVisibleHeight(vi.fn())
    expect(pane.posted).toEqual([{ sdk: 1, kind: 'visible.height.follow' }])
  })
})
