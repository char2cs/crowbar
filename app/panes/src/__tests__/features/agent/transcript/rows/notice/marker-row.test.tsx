import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import type { MarkerKind } from '@/features/agent/api/row/marker-kind'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { TranscriptRow } from '@/features/agent/transcript/rows/transcript-row'
import ledgerKinds from '@/__tests__/__fixtures__/transcript/ledger-kinds.json'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import * as chatCommands from '@/features/agent/api/chat/agent-chat-commands'

function seed(rows: LedgerRow[]) {
  openFeed('chat-1')
  for (const row of rows) applyFeedFrame('chat-1', { type: 'row', row })
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
  return chatStore.getState().feeds['chat-1']!
}

function draw(id: string, actions = noRowActions) {
  return render(<TranscriptRow actions={actions} chatId="chat-1" id={id} providers={[]} />)
}

const markerOf = (feed: ReturnType<typeof seed>) =>
  feed.order.find((id) => feed.items.get(id)?.kind === 'marker')

beforeEach(() => chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} }))
afterEach(() => vi.restoreAllMocks())

describe('MarkerRow', () => {
  it('draws the command a compaction ran beside its words in one pill', () => {
    const l = ledger()
    const feed = seed([
      l.prompt('r1', '/compact'),
      l.start('turn-1', 'r1'),
      l.end('turn-1'),
      l.row('marker', { kind: 'compaction_ended' }),
    ])
    draw(markerOf(feed)!)

    const tag = screen.getByTestId('agent-compaction-divider')
    expect(tag).toHaveTextContent('/compactCompacted')
    expect(screen.getByTestId('slash-command')).toBeInTheDocument()
  })

  const markers = (feed: ReturnType<typeof seed>) =>
    feed.order.filter((id) => feed.items.get(id)?.kind === 'marker')

  type Rows = (l: ReturnType<typeof ledger>) => LedgerRow[]
  const dividers: { name: string; rows: Rows; divider: string; text: string; absent: RegExp }[] = [
    {
      name: 'a failed turn as one divider in the board’s words',
      rows: (l) => [
        l.prompt('r1', 'hi'),
        l.start('turn-1', 'r1'),
        l.row(
          'turn_failed',
          { reason: 'provider words', detail: 'provider detail 429', kind: 'limit' },
          { turnId: 'turn-1' },
        ),
      ],
      divider: 'agent-failed-divider',
      text: 'Stopped · usage limit reached',
      absent: /429|provider words/,
    },
    {
      name: 'a turn its CLI’s exit interrupted below the reply it had begun',
      rows: (l) => [
        l.row(
          'user_message',
          { requestId: 'r1', text: 'write a story', origin: 'crowbar' },
          { turnId: 'turn-1' },
        ),
        l.start('turn-1', 'r1'),
        l.text('turn-1', 'm1', 0, 'Once upon a', false),
        l.row(
          'turn_ended',
          { status: 'interrupted', reason: 'runner_exited' },
          { turnId: 'turn-1' },
        ),
        l.row('runner_exited', { runnerId: 'run-1', reason: 'exited', exitCode: 137 }),
      ],
      divider: 'agent-interrupted-divider',
      text: 'Interrupted',
      absent: /(?!)/,
    },
    {
      name: 'a turn the reader stopped as Interrupted · you stopped this turn',
      rows: (l) => [
        l.start('turn-1'),
        l.row('turn_ended', { status: 'interrupted', reason: 'stopped' }, { turnId: 'turn-1' }),
      ],
      divider: 'agent-interrupted-divider',
      text: 'Interrupted · you stopped this turn',
      absent: /(?!)/,
    },
    {
      name: 'a lost session as one divider',
      rows: (l) => [
        l.row('session_lost', { provider: 'acme', sessionId: 'S1', reason: 'resume_refused' }),
      ],
      divider: 'agent-session-lost-divider',
      text: 'Stopped · session lost',
      absent: /(?!)/,
    },
  ]

  it.each(dividers)('draws $name, with no notice or button of its own', (shown) => {
    const feed = seed(shown.rows(ledger()))
    draw(markers(feed)[0]!)

    expect(screen.getByTestId(shown.divider)).toHaveTextContent(shown.text)
    expect(screen.queryByTestId('agent-failure-notice')).toBeNull()
    expect(screen.queryByText(shown.absent)).toBeNull()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('draws no exit sentence for a CLI that exited; only one that never started', () => {
    const l = ledger()
    for (const reason of ['exited', 'connection_lost', 'transport_overflow', 'retracted']) {
      chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
      const feed = seed([l.row('runner_exited', { runnerId: 'r1', reason, exitCode: 1 })])
      expect(markerOf(feed), reason).toBeUndefined()
    }
    chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
    const feed = seed([
      ledger().row('runner_exited', { runnerId: 'r2', reason: 'spawn_failed', exitCode: 1 }),
    ])
    draw(markerOf(feed)!)
    expect(screen.getByTestId('agent-exit-divider')).toHaveTextContent(
      'Stopped · The agent could not start',
    )
  })

  it('leaves the reason a spawn failed to the failure card', () => {
    const feed = seed([
      ledger().row('runner_exited', {
        runnerId: 'r3',
        reason: 'spawn_failed',
        exitCode: 0,
        detail: 'message too long',
      }),
    ])
    draw(markerOf(feed)!)
    expect(screen.getByTestId('agent-exit-divider')).toHaveTextContent(
      /^Stopped · The agent could not start$/,
    )
  })

  it('reads a switch of provider, model and effort as one divider', () => {
    const l = ledger()
    const feed = seed([
      l.row('marker', { kind: 'provider_switched', detail: 'provider-b' }),
      l.row('marker', { kind: 'model_changed', detail: 'model-big' }),
      l.row('marker', { kind: 'effort_changed', detail: 'low' }),
    ])
    render(
      <TranscriptRow
        actions={noRowActions}
        chatId="chat-1"
        id={markerOf(feed)!}
        providers={[{ id: 'provider-b', displayName: 'Provider B' } as never]}
      />,
    )

    expect(screen.getByTestId('agent-switch-divider')).toHaveTextContent(
      'Switched to Provider B · model-big · low effort',
    )
  })

  it('says how many older records an upgrade could not convert', () => {
    const l = ledger()
    const feed = seed([
      l.row('marker', {
        kind: 'legacy_unreadable',
        detail: '3 legacy records could not be converted',
      }),
    ])
    draw(markerOf(feed)!)
    expect(screen.getByTestId('agent-marker-notice')).toHaveTextContent(
      '3 older records could not be converted. They were written before the last upgrade.',
    )
  })

  it('lists the older records on Show them, each in its own words', () => {
    const l = ledger()
    const feed = seed([
      l.row('marker', {
        kind: 'legacy_unreadable',
        detail: '2 legacy records could not be converted',
        records: ['agent_turns u-1: bad time', 'prompt p-2: no turn holds it'],
      }),
    ])
    draw(markerOf(feed)!)
    expect(screen.queryByTestId('agent-marker-records')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show them' }))
    expect(screen.getByTestId('agent-marker-records')).toHaveTextContent(
      'agent_turns u-1: bad time',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Hide them' }))
    expect(screen.queryByTestId('agent-marker-records')).toBeNull()
  })

  it('offers Show them only where the upgrade named its records', () => {
    const feed = seed([
      ledger().row('marker', {
        kind: 'legacy_unreadable',
        detail: '3 legacy records could not be converted',
      }),
    ])
    draw(markerOf(feed)!)
    expect(screen.queryByRole('button', { name: 'Show them' })).toBeNull()
  })

  it('says a lost session carried on from Crowbar’s record, never silently', () => {
    const l = ledger()
    const feed = seed([l.row('marker', { kind: 'from_record' })])
    draw(markerOf(feed)!)
    expect(screen.getByTestId('agent-from-record-divider')).toHaveTextContent(
      'Session lost · continued from Crowbar’s record',
    )
  })

  it('says another chat holds the session, not the session id', () => {
    const l = ledger()
    const feed = seed([l.row('marker', { kind: 'session_conflict', detail: 'S-1' })])
    draw(markerOf(feed)!)
    expect(screen.getByTestId('agent-marker-notice')).toHaveTextContent(
      'This session moved to another chat.',
    )
    expect(screen.queryByText(/S-1/)).toBeNull()
  })

  it('opens the chat that holds the session from Open that chat', () => {
    const actions = { ...noRowActions, openChat: vi.fn() }
    const feed = seed([
      ledger().row('marker', { kind: 'session_conflict', detail: 'S-1', owner: 'chat-2' }),
    ])
    draw(markerOf(feed)!, actions)
    fireEvent.click(screen.getByRole('button', { name: 'Open that chat' }))
    expect(actions.openChat).toHaveBeenCalledWith('chat-2')
  })

  it('compacts from a context warning, only while compacting is on offer', () => {
    const said = 'Context is almost full. 4% left. The chat will compact on its own.'
    const feed = seed([ledger().row('marker', { kind: 'warning', detail: said })])
    const id = markerOf(feed)!
    const { unmount } = draw(id)
    expect(screen.queryByRole('button', { name: 'Compact now' })).toBeNull()
    unmount()
    const actions = { ...noRowActions, compact: vi.fn() }
    draw(id, actions)
    fireEvent.click(screen.getByRole('button', { name: 'Compact now' }))
    expect(actions.compact).toHaveBeenCalled()
  })

  it('says a warning by its first sentence in bold, the rest beside it, with no Details', () => {
    const said =
      'Provider A could not find bubblewrap on PATH. Install bubblewrap with your OS package manager.'
    draw(markerOf(seed([ledger().row('marker', { kind: 'warning', detail: said })]))!)
    const notice = screen.getByTestId('agent-marker-notice')
    expect(notice.querySelector('b')).toHaveTextContent(
      'Provider A could not find bubblewrap on PATH.',
    )
    expect(notice).toHaveTextContent('Install bubblewrap with your OS package manager.')
    expect(screen.queryByRole('button', { name: 'Details' })).toBeNull()
  })

  describe('a move', () => {
    const asked = {
      phase: 'requested' as const,
      requestId: 'm1',
      to: 'ws-b',
      parentId: 'folder-b',
      order: 2,
      label: 'feature-b',
    }
    const moveLine = (feed: ReturnType<typeof seed>) => {
      expect(feed.order.filter((id) => feed.items.get(id)?.kind === 'marker')).toHaveLength(1)
      draw(markerOf(feed)!)
      return screen.getByTestId('agent-move-divider')
    }
    beforeEach(() => resetChatStore())

    const worked = () => {
      const l = ledger()
      return { l, rows: [l.start('t1'), l.end('t1')] }
    }

    it('says where it goes while it waits for the turn', () => {
      const { l, rows } = worked()
      const feed = seed([...rows, l.row('move', asked)])
      expect(moveLine(feed)).toHaveTextContent('Moving to feature-b after this turn')
    })

    it('says where it went and the folder the chat now works in', () => {
      const l = ledger()
      const done = { phase: 'done' as const, requestId: 'm1', toDir: '/src/b', label: 'feature-b' }
      const moved = { ...done, fromDir: '/src/a' }
      const feed = seed([l.row('move', asked), l.row('move', moved)])
      expect(moveLine(feed)).toHaveTextContent('Moved to feature-b — now working in /src/b')
    })

    it('draws no marker for a move that names a prepare action', () => {
      const prepared = { ...asked, prepare: 'git.branch-out-cut' }
      const { l, rows } = worked()
      const feed = seed([...rows, l.row('move', prepared)])
      draw(markerOf(feed)!)
      expect(screen.queryByTestId('agent-move-divider')).toBeNull()
    })

    it('says a withdrawn move was cancelled', () => {
      const l = ledger()
      const feed = seed([
        l.row('move', asked),
        l.row('move', { phase: 'cancelled', requestId: 'm1' }),
      ])
      expect(moveLine(feed)).toHaveTextContent('Move cancelled')
    })

    it('says why a move failed and asks for it again where its request named', () => {
      const place = vi.spyOn(chatCommands, 'setChatPlacement').mockResolvedValue({ id: 'chat-1' })
      writeChat({ id: 'chat-1', workspaceId: 'ws-a' })
      const l = ledger()
      const failed = { phase: 'failed' as const, requestId: 'm1', reason: 'branch is gone' }
      const feed = seed([l.row('move', asked), l.row('move', failed)])
      expect(moveLine(feed)).toHaveTextContent('Move to feature-b failed: branch is gone')

      fireEvent.click(screen.getByRole('button', { name: 'Retry' }))

      expect(place).toHaveBeenCalledWith('chat-1', 'chat-1', {
        parentId: 'folder-b',
        index: 2,
        requestId: expect.any(String),
      })
    })

    it('offers no retry while another move is waiting', () => {
      writeChat({ id: 'chat-1', workspaceId: 'ws-a', pendingMove: { requestId: 'm2' } })
      const l = ledger()
      const failed = { phase: 'failed' as const, requestId: 'm1', reason: 'gone' }
      moveLine(seed([l.row('move', asked), l.row('move', failed)]))
      expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull()
    })
  })

  const drawn: Record<MarkerKind, true | string> = {
    compaction_started: 'opens a compaction; its end draws the pill',
    compaction_ended: true,
    provider_switched: true,
    model_changed: true,
    effort_changed: true,
    legacy_unreadable: true,
    from_record: true,
    stopped: 'the turn it ends draws “you stopped this turn”',
    session_changed: 'the CLI’s own bookkeeping; the transcript reads on',
    session_conflict: true,
    dead_letter: 'counted in the daemon’s health, not drawn in a chat',
    warning: true,
    notification:
      'what the CLI told its user repeats what the transcript shows; a legacy notice outside a turn stays in the ledger only',
  }

  it('draws exactly the marker kinds it decided to, of every kind the daemon writes', () => {
    const { markerKinds } = ledgerKinds
    expect(Object.keys(drawn).sort()).toEqual(markerKinds)
    for (const kind of markerKinds) {
      chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
      const feed = seed([ledger().row('marker', { kind: kind as MarkerKind, detail: 'd' })])
      expect(markerOf(feed) !== undefined, kind).toBe(drawn[kind as MarkerKind] === true)
    }
  })
})
