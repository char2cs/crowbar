import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PageSession } from '@/features/extension-page/frame/session/page-session'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { actionAnswer, gitOwner } from '@/__tests__/__fixtures__/extension-page/git-extension'

const fetched = vi.fn<typeof fetch>()

function open() {
  const sent: Record<string, unknown>[] = []
  const handlers = {
    shown: () => ({ paneId: 'b', params: {}, state: null }),
    registered: vi.fn(),
    keepState: vi.fn(),
    keepTitle: vi.fn(),
    command: vi.fn(),
    open: vi.fn((typeId: string) => typeId === 'ext.git.review'),
  }
  const session = new PageSession(gitOwner, (text) => sent.push(JSON.parse(text)), handlers)
  const say = (body: object) => session.receive(JSON.stringify({ sdk: 1, ...body }))
  const of = (kind: string) => sent.filter((frame) => frame.kind === kind)
  return { session, say, sent, of, handlers }
}

const request = { kind: 'request', id: 3, method: 'git.diff' }

beforeEach(() => {
  resetEntities()
  fetched.mockReset()
  fetched.mockImplementation(() => actionAnswer())
  vi.stubGlobal('fetch', fetched)
})
afterEach(() => vi.unstubAllGlobals())

describe('PageSession', () => {
  it.each([
    ['a dialog frame outside a dialog', { kind: 'modal.close' }],
    ['a shell frame', { kind: 'shell.openExternal', url: 'https://example.com' }],
    ['an inherited name', { kind: 'constructor' }],
    ['another page’s type', { kind: 'pane.register', typeId: 'ext.other.review' }],
    ['a request without an id', { kind: 'request', method: 'git.diff' }],
    ['another protocol version', { sdk: 2, ...request }],
  ])('refuses %s and does nothing', (_name, frame) => {
    const { say, sent, handlers } = open()
    say(frame)
    expect(sent).toEqual([expect.objectContaining({ kind: 'protocol.error' })])
    expect(fetched).not.toHaveBeenCalled()
    expect(handlers.command).not.toHaveBeenCalled()
  })

  it.each([
    ['shell.openFile', 'openFile'],
    ['shell.openRow', 'openRow'],
    ['shell.openThread', 'openThread'],
    ['shell.newThread', 'newThread'],
    ['shell.openSettings', 'openSettings'],
    ['shell.openExternal', 'openLink'],
  ])('answers %s at once with a refusal that names %s', (kind, call) => {
    const { say, sent } = open()
    say({ kind, id: 4 })
    const message = `${call} is not available on this device.`
    const error = { code: 'Unavailable', message }
    expect(sent).toEqual([{ sdk: 1, kind: 'response', id: 4, error }])
    expect(fetched).not.toHaveBeenCalled()
  })

  it('opens a tab the shell knows with its params, and refuses any other', () => {
    const { say, sent, handlers } = open()
    say({ kind: 'pane.open', typeId: 'ext.git.review', params: { path: 'a.go' } })
    expect(handlers.open).toHaveBeenCalledWith('ext.git.review', { path: 'a.go' })
    expect(sent).toEqual([])
    say({ kind: 'pane.open', typeId: 'ext.git.other', params: {} })
    say({ kind: 'pane.open', typeId: 'ext.git.review', params: { line: 1 } })
    say({ kind: 'pane.open', typeId: 'ext.git.review' })
    expect(sent.map((f) => f.kind)).toEqual(Array(3).fill('protocol.error'))
    expect(handlers.open).toHaveBeenCalledTimes(2)
  })

  it('refuses text that is no frame', () => {
    const { session, sent } = open()
    session.receive('{')
    session.receive(12)
    expect(sent.map((f) => f.kind)).toEqual(['protocol.error', 'protocol.error'])
  })

  it('registers once', () => {
    const { say, of, handlers } = open()
    say({ kind: 'pane.register', typeId: 'ext.git.review' })
    say({ kind: 'pane.register', typeId: 'ext.git.review' })
    expect(handlers.registered).toHaveBeenCalledTimes(1)
    expect(of('lifecycle')).toHaveLength(1)
    expect(of('protocol.error')).toHaveLength(1)
  })

  it('keeps what the page saves and titles, and refuses an oversized state', () => {
    const { say, of, handlers } = open()
    say({ kind: 'pane.setState', state: { view: 'conversation' } })
    say({ kind: 'pane.setTitle', title: 'Renamed' })
    say({ kind: 'pane.setState', state: 'x'.repeat(70_000) })
    expect(handlers.keepState).toHaveBeenCalledTimes(1)
    expect(handlers.keepState).toHaveBeenCalledWith({ view: 'conversation' })
    expect(handlers.keepTitle).toHaveBeenCalledWith('Renamed')
    expect(of('protocol.error')).toHaveLength(1)
  })

  it('answers once as the page, and passes a command on as it was named', async () => {
    const { say, of, handlers } = open()
    say(request)
    say({ kind: 'command.run', command: 'git.openReview' })
    await vi.waitFor(() => expect(of('response')).toHaveLength(1))
    expect(of('response')).toEqual([expect.objectContaining({ id: 3, result: null })])
    expect(JSON.parse(fetched.mock.calls[0][1]!.body as string)).toMatchObject({ origin: 'page' })
    expect(handlers.command).toHaveBeenCalledWith('git.openReview')
  })

  it('drops an answer that arrives after it stopped', async () => {
    const { session, say, sent } = open()
    say(request)
    session.stop()
    await vi.waitFor(() => expect(fetched).toHaveBeenCalled())
    await Promise.resolve()
    say(request)
    expect(sent).toEqual([])
    expect(fetched).toHaveBeenCalledTimes(1)
  })
})
