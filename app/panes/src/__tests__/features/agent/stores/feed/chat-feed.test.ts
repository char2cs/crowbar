import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PAGE_BYTES, openRows } from '@/features/agent/lib/feed-window'
import { readRow } from '@/features/agent/api/feed/chat-rows-reads'
import { attachFeed as attachReal, showFull } from '@/features/agent/stores/feed/chat-feed'
import { forgetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { chatStore } from '@/features/agent/stores/chat-store'
import { heldScopes } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { streamDaemon, streamDaemonFor } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import { delta, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { IDBFactory, IDBObjectStore } from 'fake-indexeddb'
import { getDB } from '@/lib/persistence/idb/idb'
import { loadFeed } from '@/features/agent/stores/feed/feed-cache'
import {
  SCOPE,
  feed,
  push,
  settled,
  subs,
  toolArrives,
  rowsOf,
  shown,
  store,
} from '@/__tests__/__fixtures__/transcript/chat-feed-harness'

vi.mock('@/features/agent/api/feed/chat-rows-reads', () => ({ readRow: vi.fn() }))

const held: (() => void)[] = []
const attachFeed = async (chatId: string) => {
  const detach = attachReal('local', chatId)
  held.push(detach)
  await vi.waitFor(() => expect(subs(`chat:${chatId}`).length).toBeGreaterThan(0))
  return detach
}

beforeEach(async () => {
  vi.stubGlobal('indexedDB', new IDBFactory())
  chatStore.setState({ feeds: {} })
  streamDaemon.answer = () => []
  streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
  await settled()
  streamDaemon.sent.length = 0
  vi.mocked(readRow).mockReset()
  vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame'] })
})
afterEach(async () => {
  held.splice(0).forEach((detach) => detach())
  forgetEntities('chat', ['chat-1', 'chat-2'])
  resetHostWorld()
  await settled()
  vi.useRealTimers()
})

describe('attachFeed', () => {
  it('attaching a feed holds chat:<id> and detaching releases it', async () => {
    const a = await attachFeed('chat-1')
    const b = await attachFeed('chat-1')
    expect(subs()).toEqual([
      { op: 'sub', scope: SCOPE, since: -openRows(window.innerHeight), bytes: PAGE_BYTES },
    ])
    a()
    a()
    expect(heldScopes('chat:')).toEqual([SCOPE])
    b()
    expect(heldScopes('chat:')).toEqual([])
  })

  it('listens for the page going away from the first attached feed to the last released', async () => {
    const added = vi.spyOn(window, 'addEventListener')
    const removed = vi.spyOn(window, 'removeEventListener')
    const hides = (calls: unknown[][]) => calls.filter(([type]) => type === 'pagehide').length
    const first = await attachFeed('chat-1')
    const second = await attachFeed('chat-2')
    expect(hides(added.mock.calls)).toBe(1)
    first()
    expect(hides(removed.mock.calls)).toBe(0)
    second()
    expect(hides(removed.mock.calls)).toBe(1)
    added.mockRestore()
    removed.mockRestore()
  })

  it('keeps a live feed after its last view detaches and resumes it from its seq', async () => {
    const detach = await attachFeed('chat-1')
    push({ t: 'row', row: ledger().prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    detach()
    expect(feed()).toMatchObject({ status: 'live', order: ['p:r1'] })
    expect(heldScopes('chat:')).toEqual([])

    streamDaemon.sent.length = 0
    await attachFeed('chat-1')
    expect(feed()).toMatchObject({ status: 'live', order: ['p:r1'] })
    expect(subs()).toEqual([{ op: 'sub', scope: SCOPE, since: 1, bytes: PAGE_BYTES }])
  })

  it('drops a feed that detaches before its replay lands', async () => {
    ;(await attachFeed('chat-1'))()
    expect(feed()).toBeUndefined()
  })

  it('keeps only the newest detached feeds', async () => {
    for (let i = 0; i < 9; i++) {
      await attachFeed(`c${i}`)
      push({ t: 'synced' }, `chat:c${i}`)
      held.pop()!()
    }
    expect(feed('c0')).toBeUndefined()
    expect(feed('c1')).toBeDefined()
    expect(feed('c8')).toBeDefined()
  })

  it('a deleted chat leaves its kept slot to the others', async () => {
    writeChat({ id: 'c3' })
    const stopLifecycle = followChatLifecycle()
    for (let i = 0; i < 8; i++) {
      await attachFeed(`c${i}`)
      push({ t: 'synced' }, `chat:c${i}`)
      held.pop()!()
    }
    forgetEntities('chat', ['c3'])
    await attachFeed('c8')
    push({ t: 'synced' }, 'chat:c8')
    held.pop()!()
    stopLifecycle()
    expect(feed('c3')).toBeUndefined()
    expect(feed('c0')).toBeDefined()
  })

  it('a feed kept under an older ledger epoch is dropped, so its return replays from the newest rows', async () => {
    const detach = await attachFeed('chat-1')
    push({ t: 'row', row: ledger().prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    detach()

    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e2' })
    streamDaemon.sent.length = 0
    await attachFeed('chat-1')
    expect(feed()).toMatchObject({ status: 'connecting', order: [] })
    expect(subs()).toEqual([
      { op: 'sub', scope: SCOPE, since: -openRows(window.innerHeight), bytes: PAGE_BYTES },
    ])
  })

  it('does not resume a kept feed from another host’s seq', async () => {
    const detach = await attachFeed('chat-1')
    push({ t: 'row', row: ledger().prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    detach()
    held.push(attachReal('host-9', 'chat-1'))
    await vi.waitFor(() => expect(feed()).toMatchObject({ status: 'connecting', order: [] }))
  })

  it('subs on its paired host and resumes from its seq when that host reconnects, not local', async () => {
    const host1 = streamDaemonFor('host-1')
    const subsOn = () => host1.sent.filter((r) => r.op === 'sub' && r.scope === SCOPE)
    pairRemoteHost('host-1')
    await Promise.resolve()
    host1.answer = () => []
    held.push(attachReal('host-1', 'chat-1'))
    await vi.waitFor(() =>
      expect(subsOn()).toEqual([
        { op: 'sub', scope: SCOPE, since: -openRows(window.innerHeight), bytes: PAGE_BYTES },
      ]),
    )
    expect(subs()).toEqual([])
    host1.deliver({ t: 'row', scope: SCOPE, row: ledger().prompt('r1', 'hi') })
    host1.deliver({ t: 'synced', scope: SCOPE, seq: 1 })
    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
    expect(subs()).toEqual([])
    host1.drop()
    host1.deliver({ t: 'ready', epoch: 'h1' })
    expect(subsOn().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 1, bytes: PAGE_BYTES })
  })

  it('publishes replayed rows once, at synced', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    const writes = vi.fn()
    const stop = chatStore.subscribe(writes)
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'row', row: l.start('turn-1', 'r1') })
    expect(writes).not.toHaveBeenCalled()
    push({ t: 'synced', seq: 2 })
    expect(writes).toHaveBeenCalledTimes(1)
    expect(feed()).toMatchObject({ status: 'live', seq: 2, order: ['p:r1'] })
    stop()
  })

  it('a resubscribe sends since = the last applied seq', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'row', row: l.start('turn-1', 'r1') })
    push({ t: 'synced', seq: 2 })
    expect(feed()?.order).toEqual(['p:r1'])
    push({ t: 'closed', reason: 'resync', seq: 2 })
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 2, bytes: PAGE_BYTES })

    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 2, bytes: PAGE_BYTES })
  })

  it('rebuilds from the newest rows when a resync names a seq behind the feed', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'row', row: l.prompt('r2', 'again') })
    push({ t: 'synced', seq: 2 })
    push({ t: 'closed', reason: 'resync', seq: 1 })
    expect(subs().at(-1)).toEqual({
      op: 'sub',
      scope: SCOPE,
      since: -openRows(window.innerHeight),
      bytes: PAGE_BYTES,
    })
    expect(feed()?.order).toEqual([])
  })

  it('drops a row that does not follow the last applied one, so the replay fills the hole', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    for (const id of ['r1', 'r2', 'r3']) push({ t: 'row', row: l.prompt(id, id) })
    push({ t: 'synced', seq: 3 })
    push({ t: 'closed', reason: 'resync', seq: 3 })
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 3, bytes: PAGE_BYTES })
    const [r4, r5, r6] = [l.prompt('r4', 'r4'), l.prompt('r5', 'r5'), l.prompt('r6', 'r6')]

    push({ t: 'row', row: r5 })
    for (const row of [r4, r5, r6]) push({ t: 'row', row })
    push({ t: 'synced', seq: 6 })

    expect(feed()).toMatchObject({ seq: 6, status: 'live' })
    expect(feed()?.order).toEqual(['p:r1', 'p:r2', 'p:r3', 'p:r4', 'p:r5', 'p:r6'])
  })

  it('drops a live row past the next one, so the order never skips', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'r1') })
    push({ t: 'synced', seq: 1 })
    const [r2, r3] = [l.prompt('r2', 'r2'), l.prompt('r3', 'r3')]

    push({ t: 'row', row: r3 })
    vi.advanceTimersToNextFrame()
    expect(feed()).toMatchObject({ seq: 1, order: ['p:r1'] })
    push({ t: 'row', row: r2 })
    push({ t: 'row', row: r3 })
    vi.advanceTimersToNextFrame()
    expect(feed()).toMatchObject({ seq: 3, order: ['p:r1', 'p:r2', 'p:r3'] })
  })

  it('a synced past the last applied row resubscribes from it once, then fails', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'r1') })
    push({ t: 'row', row: l.prompt('r2', 'r2') })
    const sent = streamDaemon.sent.length

    push({ t: 'synced', seq: 5 })
    expect(streamDaemon.sent.slice(sent)).toEqual([
      { op: 'unsub', scope: SCOPE },
      { op: 'sub', scope: SCOPE, since: 2, bytes: PAGE_BYTES },
    ])

    push({ t: 'synced', seq: 5 })
    expect(feed()).toMatchObject({ status: 'error', seq: 2 })
    expect(streamDaemon.sent.slice(sent)).toHaveLength(2)
  })

  it('a synced that agrees again clears the one resubscribe it allows', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'r1') })
    push({ t: 'synced', seq: 2 })
    push({ t: 'row', row: l.prompt('r2', 'r2') })
    push({ t: 'synced', seq: 2 })
    push({ t: 'row', row: l.prompt('r3', 'r3') })
    push({ t: 'synced', seq: 4 })

    expect(feed()?.status).toBe('live')
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 3, bytes: PAGE_BYTES })
  })

  it('discards an unpublished replay on a resync before synced', async () => {
    await attachFeed('chat-1')
    push({ t: 'row', row: ledger().prompt('r1', 'hi') })
    push({ t: 'closed', reason: 'resync', seq: 1 })
    expect(subs().at(-1)).toEqual({
      op: 'sub',
      scope: SCOPE,
      since: -openRows(window.innerHeight),
      bytes: PAGE_BYTES,
    })
    push({ t: 'row', row: ledger().prompt('r9', 'replayed') })
    push({ t: 'synced', seq: 1 })
    expect(feed()?.order).toEqual(['p:r9'])
  })

  it('a deleted close drops the feed and leaves the others', async () => {
    await attachFeed('chat-1')
    await attachFeed('chat-2')
    push({ t: 'synced' })
    push({ t: 'synced' }, 'chat:chat-2')
    push({ t: 'closed', reason: 'deleted' })
    expect(feed()).toBeUndefined()
    expect(feed('chat-2')?.status).toBe('live')
    expect(heldScopes('chat:')).toEqual(['chat:chat-2'])
  })

  it('a refused chat says why and is not asked for again, even after a reconnect', async () => {
    await attachFeed('chat-1')
    const unreadable = "This chat's history could not be read"
    push({ t: 'closed', reason: 'refused', problem: { code: 'unavailable', message: unreadable } })
    expect(feed()).toMatchObject({ status: 'error', error: unreadable })
    expect(heldScopes('chat:')).toEqual([])

    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
    expect(subs()).toHaveLength(1)
  })

  it('a new epoch resets every feed', async () => {
    await attachFeed('chat-1')
    await attachFeed('chat-2')
    push({ t: 'synced' })
    push({ t: 'synced' }, 'chat:chat-2')
    push({ t: 'delta', delta: delta('m1', 1, 'a') })
    push({ t: 'delta', delta: delta('m2', 1, 'b') }, 'chat:chat-2')
    vi.advanceTimersToNextFrame()
    expect(feed()?.live).not.toEqual({})

    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e2' })
    push({ t: 'synced' })
    push({ t: 'synced' }, 'chat:chat-2')
    expect(feed()).toMatchObject({ epoch: 'e2', liveTail: [], live: {} })
    expect(feed('chat-2')).toMatchObject({ epoch: 'e2', liveTail: [], live: {} })
  })

  it('applies live rows and deltas once per frame, in the order they came', async () => {
    await attachFeed('chat-1')
    push({ t: 'synced' })
    const writes = vi.fn()
    const stop = chatStore.subscribe(writes)
    const l = ledger('chat-1')
    push({ t: 'delta', delta: delta('m1', 1, 'a') })
    push({ t: 'delta', delta: delta('m1', 2, 'b') })
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'delta', delta: delta('m1', 3, 'c') })
    push({ t: 'row', row: l.text('turn-1', 'm1', 0, 'abc') })
    expect(writes).not.toHaveBeenCalled()
    vi.advanceTimersToNextFrame()
    expect(writes).toHaveBeenCalledTimes(1)
    expect(feed()?.order).toEqual(['p:r1', 'm:turn-1:m1'])
    expect(feed()?.seq).toBe(2)
    stop()
  })

  it('applies what is queued before a synced checks the head', async () => {
    await attachFeed('chat-1')
    push({ t: 'synced' })
    push({ t: 'row', row: ledger('chat-1').prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    expect(feed()).toMatchObject({ seq: 1, order: ['p:r1'] })
    expect(subs()).toHaveLength(1)
  })

  it('applies what is queued as the tab hides, and frames as they come while hidden', async () => {
    await attachFeed('chat-1')
    push({ t: 'synced' })
    const l = ledger('chat-1')
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(feed()?.order).toEqual(['p:r1'])
    push({ t: 'row', row: l.prompt('r2', 'again') })
    expect(feed()?.order).toEqual(['p:r1', 'p:r2'])
    hidden.mockRestore()
  })

  it('applies what is queued as the last view detaches, so the kept feed resumes after it', async () => {
    const detach = await attachFeed('chat-1')
    push({ t: 'synced' })
    push({ t: 'row', row: ledger('chat-1').prompt('r1', 'hi') })
    detach()
    expect(feed()?.order).toEqual(['p:r1'])
  })
})

describe('the stored feed', () => {
  const entry = () => loadFeed('local', 'chat-1')
  const window = () => -openRows(globalThis.window.innerHeight)

  it('shows a cold start’s stored rows before any daemon frame, then resumes from its cursor', async () => {
    await store(2)
    await attachFeed('chat-1')
    await vi.waitFor(() => expect(feed()).toMatchObject({ status: 'live', order: shown(2) }))
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: 2, bytes: PAGE_BYTES })

    push({ t: 'row', row: ledger('chat-1', 3).prompt('r3', 'text 3') })
    push({ t: 'synced', seq: 3 })
    vi.advanceTimersToNextFrame()
    expect(feed()).toMatchObject({ seq: 3, order: shown(3) })
  })

  it('keeps an empty thread too, so it is drawn as empty at once', async () => {
    const detach = await attachFeed('chat-1')
    push({ t: 'synced', seq: 0 })
    await settled()
    detach()
    await vi.waitFor(async () => expect(await entry()).toMatchObject({ seq: 0, order: [] }))
  })

  it('is not yet connecting while the kept copy is looked for, so no loading is said', async () => {
    let land!: () => void
    const blocked = new Promise<void>((resolve) => (land = resolve))
    const db = await getDB()
    const get = db.get.bind(db)
    vi.spyOn(db, 'get').mockImplementation(async (...args: Parameters<typeof get>) => {
      await blocked
      return get(...args)
    })
    held.push(attachReal('local', 'chat-1'))
    expect(feed()).toBeUndefined()
    land()
    await vi.waitFor(() => expect(feed()).toMatchObject({ status: 'connecting' }))
  })

  it('replays the newest window when nothing is stored', async () => {
    await attachFeed('chat-1')
    await settled()
    expect(feed()).toMatchObject({ status: 'connecting', order: [] })
    expect(subs()).toEqual([{ op: 'sub', scope: SCOPE, since: window(), bytes: PAGE_BYTES }])
  })

  it('sends one sub on a hit, at the cursor, with no window replay', async () => {
    await store(2)
    await attachFeed('chat-1')
    await vi.waitFor(() => expect(feed()?.order).toEqual(shown(2)))
    expect(subs()).toEqual([{ op: 'sub', scope: SCOPE, since: 2, bytes: PAGE_BYTES }])
  })

  it('holds the scope until the cache read settles, so a slow read delays the one sub, not doubles it', async () => {
    await store(2)
    let land!: () => void
    const blocked = new Promise<void>((resolve) => (land = resolve))
    const db = await getDB()
    const get = db.get.bind(db)
    vi.spyOn(db, 'get').mockImplementation(async (...args: Parameters<typeof get>) => {
      await blocked
      return get(...args)
    })
    held.push(attachReal('local', 'chat-1'))
    expect(subs()).toEqual([])
    land()
    await vi.waitFor(() => expect(subs()).toHaveLength(1))
    expect(subs()[0]).toMatchObject({ since: 2 })
  })

  it('asks for the window when the cache read fails', async () => {
    await store(2)
    const db = await getDB()
    vi.spyOn(db, 'get').mockRejectedValue(new Error('unreadable'))
    await attachFeed('chat-1')
    expect(subs()).toEqual([{ op: 'sub', scope: SCOPE, since: window(), bytes: PAGE_BYTES }])
  })

  it('replaces a copy of another run in one write, with the window of the new run', async () => {
    await store(2, 'old-run')
    await attachFeed('chat-1')
    await vi.waitFor(() => expect(feed()?.order).toEqual(shown(2)))
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: window(), bytes: PAGE_BYTES })
    const writes = vi.fn()
    const stop = chatStore.subscribe(writes)
    const [r1, r2] = rowsOf(2)
    push({ t: 'row', row: r1, from: 0 })
    push({ t: 'row', row: r2 })
    expect(writes).not.toHaveBeenCalled()
    push({ t: 'synced', seq: 2 })
    stop()
    expect(writes).toHaveBeenCalledTimes(1)
    expect(feed()).toMatchObject({ epoch: 'e1', seq: 2, order: shown(2) })
    await settled()
    expect((await entry())?.epoch).toBe('e1')
  })

  it('shows what the daemon has when it holds more rows than the copy', async () => {
    await store(1)
    await attachFeed('chat-1')
    await vi.waitFor(() => expect(feed()?.order).toEqual(shown(1)))
    const [, r2, r3] = rowsOf(3)
    push({ t: 'row', row: r2 })
    push({ t: 'row', row: r3 })
    push({ t: 'synced', seq: 3 })
    vi.advanceTimersToNextFrame()
    expect(feed()).toMatchObject({ seq: 3, order: shown(3) })
  })

  it.each([
    { answer: 'holds fewer rows than the copy', frame: { t: 'synced', seq: 1 } },
    { answer: 'answers with a resync', frame: { t: 'closed', reason: 'resync', seq: 1 } },
  ])('replays the window when the daemon $answer', async ({ frame }) => {
    await store(3)
    await attachFeed('chat-1')
    await vi.waitFor(() => expect(feed()?.order).toEqual(shown(3)))
    push(frame)
    expect(feed()?.order).toEqual(shown(3))
    expect(subs().at(-1)).toEqual({ op: 'sub', scope: SCOPE, since: window(), bytes: PAGE_BYTES })
    push({ t: 'row', row: rowsOf(1)[0], from: 0 })
    push({ t: 'synced', seq: 1 })
    expect(feed()).toMatchObject({ seq: 1, order: shown(1) })
    await settled()
    expect((await entry())?.seq).toBe(1)
  })

  it('writes the feed through as its replay settles and as live rows land', async () => {
    await attachFeed('chat-1')
    const [r1, r2] = rowsOf(2)
    push({ t: 'row', row: r1 })
    push({ t: 'synced', seq: 1 })
    await settled()
    expect((await entry())?.seq).toBe(1)
    push({ t: 'row', row: r2 })
    vi.advanceTimersToNextFrame()
    await settled()
    expect((await entry())?.order).toEqual(shown(2))
  })

  it('keeps a previewed row’s mark in the stored copy, and stores the whole row once it is fetched', async () => {
    await attachFeed('chat-1')
    const cut = {
      ...ledger().row('reasoning', { text: 'cut' }, { turnId: 't1' }),
      trimmed: ['text'],
    }
    push({ t: 'row', row: cut })
    push({ t: 'synced', seq: 1 })
    await settled()
    expect((await entry())?.items.get('r:1')).toMatchObject({ text: 'cut', fullSeq: 1 })

    vi.mocked(readRow).mockResolvedValue({ ...cut, body: { text: 'whole' }, trimmed: undefined })
    await showFull('chat-1', 'r:1')
    expect(readRow).toHaveBeenCalledWith('local', 'chat-1', 1)
    expect(feed()?.items.get('r:1')).toMatchObject({ text: 'whole', fullSeq: undefined })
    await settled()
    expect((await entry())?.items.get('r:1')).toMatchObject({ text: 'whole', fullSeq: undefined })
  })

  it('writes a running turn through when it settles, not on each live row and delta', async () => {
    await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    await settled()
    const puts = vi.spyOn(IDBObjectStore.prototype, 'put')

    push({ t: 'row', row: l.start('turn-1', 'r1') })
    for (let n = 1; n <= 1000; n++) {
      push({ t: 'delta', delta: delta('m1', n, 'x', { turnId: 'turn-1' }) })
      if (n % 10 === 0) await toolArrives(l, n)
    }
    await settled()
    expect(puts).not.toHaveBeenCalled()

    push({ t: 'row', row: l.end('turn-1') })
    vi.advanceTimersToNextFrame()
    await settled()
    expect(puts).toHaveBeenCalledTimes(1)
    puts.mockRestore()
    expect((await entry())?.seq).toBe(l.seq)
  })

  it('writes a running turn through as the last view detaches and as the tab hides', async () => {
    const detach = await attachFeed('chat-1')
    const l = ledger()
    push({ t: 'row', row: l.prompt('r1', 'hi') })
    push({ t: 'row', row: l.start('turn-1', 'r1') })
    push({ t: 'synced', seq: 2 })
    push({ t: 'row', row: l.tool('turn-1', 'a', 'post') })
    vi.advanceTimersToNextFrame()
    await settled()
    expect((await entry())?.seq).toBe(2)
    detach()
    await settled()
    expect((await entry())?.seq).toBe(3)
  })

  it('is forgotten with its deleted chat and with a restarted daemon', async () => {
    writeChat({ id: 'chat-1' })
    const stopLifecycle = followChatLifecycle()
    await store(1)
    await store(1, 'e1', 'chat-2')
    forgetEntities('chat', ['chat-1'])
    await settled()
    expect(await entry()).toBeUndefined()
    expect(await loadFeed('local', 'chat-2')).toBeDefined()
    stopLifecycle()

    streamDaemon.drop()
    streamDaemon.deliver({ t: 'ready', epoch: 'e2' })
    await settled()
    expect(await loadFeed('local', 'chat-2')).toBeUndefined()
  })

  it('works as before when the database cannot open', async () => {
    const broken = new IDBFactory()
    vi.spyOn(broken, 'open').mockImplementation(() => {
      throw new DOMException('denied', 'SecurityError')
    })
    vi.stubGlobal('indexedDB', broken)
    await attachFeed('chat-1')
    push({ t: 'row', row: rowsOf(1)[0] })
    push({ t: 'synced', seq: 1 })
    await settled()
    expect(feed()).toMatchObject({ status: 'live', order: shown(1) })
  })
})
