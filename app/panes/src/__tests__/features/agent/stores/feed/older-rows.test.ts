import { IDBFactory } from 'fake-indexeddb'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { readOlderRows } from '@/features/agent/api/feed/chat-rows-reads'
import type { RowsPage } from '@/features/agent/api/feed/rows-page'
import { ApiError } from '@/lib/errors/problem/api-error'
import { attachFeed as attachReal, loadOlder } from '@/features/agent/stores/feed/chat-feed'
import { chatStore } from '@/features/agent/stores/chat-store'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { applyReady } from '@/features/agent/stores/fold/fold-live'
import { emptyFeed, FeedFold } from '@/features/agent/stores/fold/feed-fold'
import { fillFull, prependOlder } from '@/features/agent/stores/feed/older-rows'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import type { SubagentItem } from '@/features/agent/stores/item/work/subagent-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'

vi.mock('@/features/agent/api/feed/chat-rows-reads', () => ({ readOlderRows: vi.fn() }))

function windowOf(rows: LedgerRow[], from: number) {
  const fold = new FeedFold(emptyFeed())
  fold.startAt(from)
  for (const row of rows) fold.apply(row)
  return applyReady(fold.finish(), 'e1')
}

function turns(n: number) {
  const l = ledger()
  const rows: LedgerRow[] = []
  for (let i = 1; i <= n; i++) {
    rows.push(l.prompt(`r${i}`, `q${i}`), l.start(`t${i}`, `r${i}`))
    rows.push(l.text(`t${i}`, 'm1', 0, `a${i}`, true), l.end(`t${i}`))
  }
  return rows
}

function textOrTool(feed: ChatFeed, id: string) {
  const item = feed.items.get(id)
  if (item?.kind === 'text') return { text: item.text, settled: item.settled }
  return item?.kind === 'tool' ? { status: item.status } : { id }
}

describe('prependOlder', () => {
  it('lays an older page above the held rows as the whole feed would have folded them', async () => {
    const rows = turns(4)
    const whole = applyReady(applyRows(emptyFeed(), rows), 'e1')
    const held = windowOf(rows.slice(8), 8)
    const merged = prependOlder(held, rows.slice(0, 8), 0)
    expect(merged.order).toEqual(whole.order)
    expect(merged).toMatchObject({ from: 0, seq: 16, status: 'live', epoch: 'e1' })
    expect(merged.facts.prompts).toEqual(whole.facts.prompts)
    expect(merged.facts.running).toEqual(whole.facts.running)
    for (const id of whole.order) expect(merged.items.get(id)).toEqual(whole.items.get(id))
  })

  it('shares the held items it does not touch, and moves from to where the page begins', async () => {
    const rows = turns(3)
    const held = windowOf(rows.slice(8), 8)
    const merged = prependOlder(held, rows.slice(4, 8), 4)
    expect(merged.from).toBe(4)
    expect(merged.order).toEqual(['p:r2', 'm:t2:m1', 'p:r3', 'm:t3:m1'])
    expect(merged.items.get('p:r3')).toBe(held.items.get('p:r3'))
  })

  it('takes over what the older page says stood before it', () => {
    const rows = turns(3)
    const held = { ...windowOf(rows.slice(8), 8), earlierWork: { steps: 9, since: '' } }
    const earlier = { steps: 4, since: '' }
    expect(prependOlder(held, rows.slice(4, 8), 4, earlier).earlierWork).toBe(earlier)
    expect(prependOlder(held, rows.slice(0, 8), 0).earlierWork).toBeUndefined()
  })

  it('keeps the held copy of an item both pages name', async () => {
    const rows = turns(2)
    const held = windowOf(rows.slice(4), 4)
    const again = prependOlder(held, rows.slice(0, 4), 0)
    expect(prependOlder(again, rows.slice(0, 4), 0).order).toEqual(again.order)
  })
})

describe('a turn cut across pages', () => {
  const l = ledger()
  const rows = [
    l.prompt('r1', 'go'),
    l.start('t1', 'r1'),
    l.tool('t1', 'x1', 'pre'),
    l.tool('t1', 'x1', 'post'),
    l.text('t1', 'm1', 0, 'one '),
    l.text('t1', 'm1', 1, 'two', true),
    l.tool('t1', 'x2', 'post'),
    l.end('t1'),
  ]
  const carried = (from: number) => rows.slice(0, 2).concat(rows.slice(from))

  it.each([3, 4, 5, 6])('reads the same as the whole when cut after row %i', (from) => {
    const whole = applyReady(applyRows(emptyFeed(), rows), 'e1')
    const merged = prependOlder(windowOf(carried(from), from), rows.slice(0, from), 0)
    expect(merged.order).toEqual(whole.order)
    for (const id of whole.order) expect(merged.items.get(id)).toMatchObject(textOrTool(whole, id))
  })

  it('leaves no work running that a page shows only the start of', () => {
    const held = windowOf([rows[0], rows[1], rows[6], rows[7]] as LedgerRow[], 6)
    const merged = prependOlder(held, [rows[2] as LedgerRow], 2)
    expect(merged.items.get('t:x1')).toMatchObject({ status: 'abandoned' })
  })
})

describe('fillFull', () => {
  let l = ledger()
  beforeEach(() => {
    l = ledger()
  })
  const edit = (diff: string, trimmed?: string[]) => ({
    ...l.row(
      'tool_call',
      { toolId: 'x1', phase: 'post', name: 'Edit', kind: 'edit', diff },
      { turnId: 't1' },
    ),
    trimmed,
  })

  it.each(['diff', 'output'])(
    'marks an item whose %s was cut with the seq of the whole row',
    async (field) => {
      const cut = edit('+a\n', [field])
      const feed = applyRows(emptyFeed(), [cut])
      expect(feed.items.get('t:x1')).toMatchObject({ fullSeq: cut.seq })
    },
  )

  it('swaps in the whole diff, text or result and clears the mark', async () => {
    const cut = edit('+a\n', ['diff'])
    const reasoning = {
      ...l.row('reasoning', { text: 'cut' }, { turnId: 't1' }),
      trimmed: ['text'],
    }
    const spawn = l.row('subagent', { phase: 'start', spawnToolId: 'sp' }, { turnId: 't1' })
    const done = {
      ...l.row('subagent', { phase: 'result', spawnToolId: 'sp', result: 'cut' }, { turnId: 't1' }),
      trimmed: ['result'],
    }
    const feed = applyRows(emptyFeed(), [cut, reasoning, spawn, done])
    const rid = `r:${reasoning.seq}`
    let next = fillFull(feed, 't:x1', { ...cut, body: { ...cut.body, diff: '+a\n+b\n' } })
    next = fillFull(next, rid, { ...reasoning, body: { text: 'whole' }, trimmed: undefined })
    next = fillFull(next, 's:sp', { ...done, body: { ...done.body, result: 'whole' } })
    expect(next.items.get('t:x1') as ToolItem).toMatchObject({ body: { diff: '+a\n+b\n' } })
    expect((next.items.get('t:x1') as ToolItem).fullSeq).toBeUndefined()
    expect(next.items.get(rid) as ReasoningItem).toMatchObject({ text: 'whole' })
    expect(next.items.get('s:sp') as SubagentItem).toMatchObject({ result: 'whole' })
    expect((next.items.get('s:sp') as SubagentItem).fullSeq).toBeUndefined()
  })

  it('swaps in the whole message, told in one piece or as the last of several', () => {
    const user = { ...l.prompt('r1', 'cut'), trimmed: ['text'] }
    const first = l.text('t1', 'm1', 0, 'one ')
    const second = { ...l.text('t1', 'm1', 1, 'cut', true), trimmed: ['text'] }
    const feed = applyRows(emptyFeed(), [user, first, second])
    expect(feed.items.get('p:r1')).toMatchObject({ fullSeq: user.seq })
    expect(feed.items.get('m:t1:m1')).toMatchObject({ fullSeq: second.seq, text: 'one cut' })
    let next = fillFull(feed, 'p:r1', { ...user, body: { ...user.body, text: 'whole' } })
    next = fillFull(next, 'm:t1:m1', { ...second, body: { ...second.body, text: 'two' } })
    expect(next.items.get('p:r1')).toMatchObject({ text: 'whole', fullSeq: undefined })
    expect(next.items.get('m:t1:m1')).toMatchObject({ text: 'one two', fullSeq: undefined })
  })

  it('swaps in the whole output of a previewed call and clears the mark', async () => {
    const cut = {
      ...l.row(
        'tool_call',
        { toolId: 'o1', phase: 'post', name: 'Bash', output: 'cut' },
        { turnId: 't1' },
      ),
      trimmed: ['output'],
    }
    const feed = applyRows(emptyFeed(), [cut])
    expect((feed.items.get('t:o1') as ToolItem).fullSeq).toBe(cut.seq)
    const next = fillFull(feed, 't:o1', { ...cut, body: { ...cut.body, output: 'whole' } })
    expect(next.items.get('t:o1') as ToolItem).toMatchObject({ body: { output: 'whole' } })
    expect((next.items.get('t:o1') as ToolItem).fullSeq).toBeUndefined()
  })

  it('leaves the feed as it was for an item that is gone', async () => {
    const feed = applyRows(emptyFeed(), [])
    expect(fillFull(feed, 't:nope', edit('x'))).toBe(feed)
  })
})

describe('older turns over REST', () => {
  const SCOPE = 'chat:chat-1'
  const feed = () => chatStore.getState().feeds['chat-1']
  const push = (frame: object) => streamDaemon.deliver({ scope: SCOPE, ...frame })
  const subs = () => streamDaemon.sent.filter((r) => r.op === 'sub' && r.scope === SCOPE)
  const held: (() => void)[] = []
  const attachFeed = async (chatId: string) => {
    held.push(attachReal('local', chatId))
    await vi.waitFor(() => expect(subs().length).toBeGreaterThan(0))
  }

  beforeEach(() => {
    vi.stubGlobal('indexedDB', new IDBFactory())
    chatStore.setState({ feeds: {} })
    vi.mocked(readOlderRows).mockReset()
    streamDaemon.answer = () => []
    streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
    streamDaemon.sent.length = 0
  })
  afterEach(() => held.splice(0).forEach((detach) => detach()))

  const l = ledger('chat-1', 39)
  const [p39, s39, p41, s41] = [
    l.prompt('r39', 'older'),
    l.start('turn-39', 'r39'),
    l.prompt('r41', 'newest'),
    l.start('turn-41', 'r41'),
  ]
  const opened = async () => {
    await attachFeed('chat-1')
    push({ t: 'row', row: p41, from: 40, earlier: { steps: 9, since: '' } })
    push({ t: 'row', row: s41 })
    push({ t: 'synced', seq: 42 })
  }
  it('opens on a window and pages older turns over REST, never through the stream', async () => {
    await opened()
    expect(feed()).toMatchObject({ status: 'live', from: 40, seq: 42, order: ['p:r41'] })
    expect(feed()?.earlierWork?.steps).toBe(9)
    const earlier = { steps: 4, since: '' }
    vi.mocked(readOlderRows).mockResolvedValue({ rows: [p39, s39], from: 38, more: true, earlier })

    await loadOlder('chat-1')
    expect(readOlderRows).toHaveBeenCalledWith('local', 'chat-1', 40)
    expect(feed()).toMatchObject({ from: 38, seq: 42, order: ['p:r39', 'p:r41'] })
    expect(feed()?.earlierWork).toBe(earlier)
    expect(subs()).toHaveLength(1)
  })

  it('holds the chat from its start once a page says nothing is older', async () => {
    await opened()
    vi.mocked(readOlderRows).mockResolvedValue({ rows: [p39, s39], from: 38, more: false })
    await loadOlder('chat-1')
    expect(feed()?.from).toBe(0)
    await loadOlder('chat-1')
    expect(readOlderRows).toHaveBeenCalledTimes(1)
  })

  it('asks once at a time, and again after a page failed', async () => {
    await opened()
    const page = { rows: [p39, s39], from: 38, more: true }
    vi.mocked(readOlderRows).mockRejectedValueOnce(new ApiError('offline', 503))
    await loadOlder('chat-1')
    expect(feed()).toMatchObject({ from: 40, order: ['p:r41'], older: 'missing' })

    vi.mocked(readOlderRows).mockResolvedValue(page)
    await Promise.all([loadOlder('chat-1'), loadOlder('chat-1')])
    expect(readOlderRows).toHaveBeenCalledTimes(2)
    expect(feed()?.from).toBe(38)
    expect(feed()?.older).toBeUndefined()
  })

  it('drops a page that lands after the feed was replayed under it', async () => {
    await opened()
    let land!: (page: RowsPage) => void
    vi.mocked(readOlderRows).mockReturnValue(new Promise((resolve) => (land = resolve)))
    const loading = loadOlder('chat-1')
    push({ t: 'closed', reason: 'resync', seq: 42 })
    land({ rows: [p39, s39], from: 38, more: true })
    await loading
    expect(feed()?.order).toEqual(['p:r41'])
  })

  it('asks for no older turns when the feed holds the chat from its start', async () => {
    await attachFeed('chat-1')
    push({ t: 'row', row: ledger().prompt('r1', 'hi') })
    push({ t: 'synced', seq: 1 })
    await loadOlder('chat-1')
    expect(readOlderRows).not.toHaveBeenCalled()
  })
})
