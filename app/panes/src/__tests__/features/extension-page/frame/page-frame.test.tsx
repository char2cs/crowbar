import { act, fireEvent, render, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PageFrame, type PageFrameProps } from '@/features/extension-page/frame/page-frame'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const stream = vi.hoisted(() => ({
  held: [] as string[],
  listeners: new Set<(data: unknown, id?: string) => void>(),
}))
vi.mock('@/core/stream/stream', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/core/stream/stream')>()),
  holdScope: (hostId: string, scope: string) => {
    const hold = `${hostId} ${scope}`
    stream.held.push(hold)
    return () => stream.held.splice(stream.held.indexOf(hold), 1)
  },
  onSignal: (
    _hostId: string,
    _scope: string,
    _kind: string,
    cb: (data: unknown, id?: string) => void,
  ) => {
    stream.listeners.add(cb)
    return () => stream.listeners.delete(cb)
  },
}))

const fetched = vi.fn<typeof fetch>()
const answer = (status: number, body: unknown) =>
  Promise.resolve(
    new Response(JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    }),
  )
const answered = (data: unknown) => answer(200, { success: true, data })

const props = (over: Partial<PageFrameProps> = {}): PageFrameProps => ({
  owner: {
    extensionId: 'git',
    typeId: 'ext.git.review',
    hostId: 'local',
    spaceId: 's1',
    threadId: 't1',
  },
  entry: 'ui/index.html#review',
  paneId: 'buffer-1',
  title: 'Branch review',
  params: { threadId: 't1' },
  state: { view: 'files' },
  active: true,
  keepState: vi.fn(),
  keepTitle: vi.fn(),
  command: vi.fn(),
  followUp: vi.fn(),
  ...over,
})

type Frame = Record<string, unknown> & { kind: string }

function mount(given: PageFrameProps = props()) {
  const view = render(<PageFrame {...given} />)
  const frame = () => view.container.querySelector('iframe')!
  const page = frame().contentWindow!
  const posted = vi.spyOn(page, 'postMessage').mockImplementation(() => {})
  const sent = () => posted.mock.calls.map(([text]) => JSON.parse(text as string) as Frame)
  const say = (body: object, source: Window | null = page) =>
    act(() => {
      const data = JSON.stringify({ sdk: 1, ...body })
      window.dispatchEvent(new MessageEvent('message', { data, source }))
    })
  const register = () => say({ kind: 'pane.register', typeId: 'ext.git.review' })
  const of = (kind: string) => sent().filter((f) => f.kind === kind)
  return { ...view, given, frame, posted, sent, say, register, of }
}

const request = { kind: 'request', id: 3, method: 'git.diff', params: { path: 'a' } }

beforeEach(() => {
  resetEntities()
  stream.held.length = 0
  stream.listeners.clear()
  fetched.mockReset()
  fetched.mockImplementation(() => answered({ value: '{"n":1}' }))
  vi.stubGlobal('fetch', fetched)
})
afterEach(() => vi.unstubAllGlobals())

describe('PageFrame', () => {
  it('frames its own bundle with scripts only', () => {
    const { frame } = mount()
    expect(frame().getAttribute('sandbox')).toBe('allow-scripts')
    expect(frame().getAttribute('src')).toBe('/v1/ext/git/ui/index.html?t=ext.git.review#review')
  })

  it('mounts the page that registers with its params and saved state, then theme and settings', () => {
    const { register, sent, posted } = mount()
    register()
    expect(sent()[0]).toEqual({
      sdk: 1,
      kind: 'lifecycle',
      event: 'mount',
      paneId: 'buffer-1',
      params: { threadId: 't1' },
      state: { view: 'files' },
    })
    expect(sent().map((f) => f.kind)).toEqual(['lifecycle', 'theme', 'settings', 'lifecycle'])
    expect(sent()[3]).toMatchObject({ event: 'activate' })
    expect(posted.mock.calls.every((call) => (call as unknown[])[1] === '*')).toBe(true)
  })

  it('posts nothing for a message from another window', () => {
    const { say, sent } = mount()
    say({ kind: 'pane.register', typeId: 'ext.git.review' }, window)
    say(request, window)
    say(request, null)
    expect(sent()).toEqual([])
    expect(fetched).not.toHaveBeenCalled()
  })

  it('posts a request to its own extension and ids whatever the frame says', async () => {
    const { say, of } = mount()
    say({
      ...request,
      extensionId: 'evil',
      spaceId: 'other',
      threadId: 'other',
      folderId: 'other',
      hostId: 'other',
    })
    await waitFor(() => expect(of('response')).toHaveLength(1))
    expect(of('response')[0]).toMatchObject({ id: 3, result: { n: 1 } })
    expect(fetched).toHaveBeenCalledTimes(1)
    const [url, init] = fetched.mock.calls[0]
    expect(url).toBe('/v1/ext/git/action')
    expect(JSON.parse(init!.body as string)).toEqual({
      id: 'git.diff',
      origin: 'page',
      spaceId: 's1',
      threadId: 't1',
      values: { path: 'a' },
    })
  })

  it.each([
    ['needs_approval', 403, 'NeedsApproval'],
    ['forbidden', 403, 'PermissionDenied'],
    ['invalid_argument', 400, 'InvalidParams'],
    ['unavailable', 503, 'Unavailable'],
    ['conflict', 409, 'Rejected'],
  ])('answers a %s refusal as %s', async (code, status, rpc) => {
    fetched.mockImplementation(() => answer(status, { success: false, error: 'no', code }))
    const { say, of } = mount()
    say(request)
    await waitFor(() => expect(of('response')).toHaveLength(1))
    expect(of('response')[0]).toMatchObject({ id: 3, error: { code: rpc, message: 'no' } })
  })

  it('answers an offline host with an error and keeps the frame', async () => {
    fetched.mockImplementation(() => Promise.reject(new TypeError('offline')))
    const { say, of, frame } = mount()
    say(request)
    await waitFor(() => expect(of('response')).toHaveLength(1))
    expect(of('response')[0]).toMatchObject({ error: { code: 'Unavailable' } })
    expect(frame()).toBeInTheDocument()
  })

  it.each([
    [{ kind: 'modal.close' }],
    [{ kind: 'shell.openExternal', url: 'https://example.com' }],
    [{ kind: 'constructor' }],
    [{ kind: 'pane.register', typeId: 'ext.other.review' }],
  ])('refuses %o and does nothing', (frame) => {
    const { say, sent, given } = mount()
    say(frame)
    expect(sent()).toEqual([expect.objectContaining({ kind: 'protocol.error' })])
    expect(fetched).not.toHaveBeenCalled()
    expect(given.command).not.toHaveBeenCalled()
  })

  it('keeps what the page saves and titles, and refuses an oversized state', () => {
    const { say, of, given } = mount()
    say({ kind: 'pane.setState', state: { view: 'conversation' } })
    say({ kind: 'pane.setTitle', title: 'Renamed' })
    say({ kind: 'pane.setState', state: 'x'.repeat(70_000) })
    expect(given.keepState).toHaveBeenCalledTimes(1)
    expect(given.keepState).toHaveBeenCalledWith({ view: 'conversation' })
    expect(given.keepTitle).toHaveBeenCalledWith('Renamed')
    expect(of('protocol.error')).toHaveLength(1)
  })

  it('hands a follow-up on once, and a command as it was named', async () => {
    fetched.mockImplementation(() =>
      answered({ value: '', then: { kind: 'open-thread', thread: 't9' } }),
    )
    const { say, given, of } = mount()
    say(request)
    say({ kind: 'command.run', command: 'git.openReview' })
    await waitFor(() => expect(given.followUp).toHaveBeenCalledTimes(1))
    expect(given.followUp).toHaveBeenCalledWith({ kind: 'open-thread', thread: 't9' })
    expect(given.command).toHaveBeenCalledWith('git.openReview')
    expect(of('response')[0]).toMatchObject({ result: null })
  })

  it('relays only its extension’s subscribed events and lets the stream go', () => {
    const { say, of, unmount } = mount()
    say({ kind: 'subscribe', id: 1, event: 'git.review-changed' })
    say({ kind: 'subscribe', id: 2, event: 'git.status-changed' })
    expect(stream.held).toEqual(['local space:s1'])
    const emit = (name: string, owner: string) =>
      act(() => stream.listeners.forEach((hear) => hear({ name, payload: { n: 1 } }, owner)))
    emit('git.review-changed', 'other')
    emit('git.else', 'git')
    emit('git.review-changed', 'git')
    expect(of('extension.event')).toEqual([
      {
        sdk: 1,
        kind: 'extension.event',
        extensionId: 'git',
        spaceId: 's1',
        name: 'git.review-changed',
        payload: { n: 1 },
      },
    ])
    say({ kind: 'unsubscribe', id: 1 })
    emit('git.review-changed', 'git')
    expect(of('extension.event')).toHaveLength(1)
    unmount()
    expect(stream.listeners.size).toBe(0)
    expect(stream.held).toEqual([])
  })

  it('deactivates and activates with the latest saved state, and destroys on the way out', () => {
    const { register, say, sent, of, rerender, given, unmount } = mount()
    register()
    say({ kind: 'pane.setState', state: { view: 'conversation' } })
    rerender(<PageFrame {...given} state={{ view: 'conversation' }} active={false} />)
    expect(sent().at(-1)).toMatchObject({ event: 'deactivate', state: { view: 'conversation' } })
    rerender(<PageFrame {...given} state={{ view: 'conversation' }} active />)
    expect(sent().at(-1)).toMatchObject({ event: 'activate' })
    unmount()
    expect(of('lifecycle').at(-1)).toMatchObject({ event: 'destroy' })
  })

  it('sends the theme and settings again when they change', () => {
    const { register, of } = mount()
    register()
    act(() =>
      useSettingsStore.setState(({ settings }) => ({
        settings: { ...settings, theme: 'another' },
      })),
    )
    expect(of('theme')).toHaveLength(2)
    expect(of('settings')).toHaveLength(2)
  })

  it('stops answering a frame that navigated away, until it is reloaded', () => {
    const { frame, say, sent, getByRole, container } = mount()
    fireEvent.load(frame())
    fireEvent.load(frame())
    expect(container.querySelector('iframe')).toBeNull()
    say(request)
    expect(sent()).toEqual([])
    expect(fetched).not.toHaveBeenCalled()
    fireEvent.click(getByRole('button', { name: 'Reload' }))
    expect(container.querySelector('iframe')).not.toBeNull()
  })
})
