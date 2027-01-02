import { fireEvent, render, screen } from '@testing-library/react'
import { IDBFactory } from 'fake-indexeddb'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { drawTranscript as draw } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { chatStore } from '@/features/agent/stores/chat-store'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { failFeed, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { TranscriptStatus } from '@/features/agent/transcript/transcript-status'

describe('TranscriptStatus', () => {
  it.each([
    { name: 'loading while the feed connects', status: 'connecting', text: 'Loading messages…' },
    { name: 'the refusal when the feed errors', status: 'error', text: 'no access' },
  ] as const)('shows $name', ({ status, text }) => {
    render(
      <TranscriptStatus
        chatId="chat-1"
        status={status}
        empty
        refusal="no access"
        onOpenTerminal={vi.fn()}
      />,
    )
    expect(screen.getByText(text, { exact: false })).toBeInTheDocument()
  })

  it('offers the terminal and a default message when the feed errors without a reason', () => {
    const open = vi.fn()
    render(
      <TranscriptStatus
        chatId="chat-1"
        status="error"
        empty
        refusal={undefined}
        onOpenTerminal={open}
      />,
    )
    expect(screen.getByText(/Crowbar keeps trying/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Terminal' }))
    expect(open).toHaveBeenCalled()
  })

  it.each([
    { name: 'rows exist', status: 'error', empty: false },
    { name: 'the feed is live', status: 'live', empty: true },
  ] as const)('shows nothing when $name', ({ status, empty }) => {
    const { container } = render(
      <TranscriptStatus
        chatId="chat-1"
        status={status}
        empty={empty}
        refusal="x"
        onOpenTerminal={vi.fn()}
      />,
    )
    expect(container).toBeEmptyDOMElement()
  })
})

const SCOPE = 'chat:chat-1'
const subs = () => streamDaemon.sent.filter((r) => r.op === 'sub' && r.scope === SCOPE)
const reconnect = () => streamDaemon.deliver({ t: 'ready', epoch: 'e1' })
const row = (seq: number, window: { from?: number } = {}) => {
  const told = ledger('chat-1', seq).prompt(`r${seq}`, 'hi')
  streamDaemon.deliver({ t: 'row', scope: SCOPE, row: told, ...window })
}

describe('waiting for a chat whose connection keeps ending', () => {
  const status = () => chatStore.getState().feeds['chat-1']?.status
  const wait = () => {
    const { redraw } = draw({ status: status() })
    return () => redraw({ status: status() })
  }
  let detach = () => {}

  beforeEach(async () => {
    vi.stubGlobal('indexedDB', new IDBFactory())
    chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
    streamDaemon.answer = () => []
    reconnect()
    streamDaemon.sent.length = 0
    detach = attachFeed('local', 'chat-1')
    await vi.waitFor(() => expect(subs()).toHaveLength(1))
  })
  afterEach(() => detach())

  it('asks on from the last row it has and waits while each try brings more', () => {
    row(7, { from: 6 })
    streamDaemon.drop()
    reconnect()
    expect(subs().at(-1)).toMatchObject({ since: 7 })
    row(8)
    streamDaemon.drop()
    reconnect()
    expect(subs().at(-1)).toMatchObject({ since: 8 })
    expect(status()).toBe('connecting')
  })

  it('says so once a try brought nothing, and shows the chat when a later one does', () => {
    const redraw = wait()
    streamDaemon.drop()
    reconnect()
    streamDaemon.drop()
    redraw()
    expect(screen.queryByText('Loading messages…')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument()
    reconnect()
    row(7, { from: 6 })
    streamDaemon.deliver({ t: 'synced', scope: SCOPE, seq: 7 })
    expect(status()).toBe('live')
  })

  it('asks anew when the person tries again', () => {
    const redraw = wait()
    streamDaemon.drop()
    reconnect()
    streamDaemon.drop()
    reconnect()
    redraw()
    const before = subs().length
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(status()).toBe('connecting')
    expect(subs()).toHaveLength(before + 1)
  })

  it('tries again a chat the daemon had refused', () => {
    streamDaemon.deliver({
      ...{ t: 'closed', scope: SCOPE, reason: 'refused' },
      problem: { code: 'unavailable', message: 'unreadable' },
    })
    draw({ status: status() })
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(subs()).toHaveLength(2)
  })
})

beforeEach(() => chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} }))

describe('TranscriptStatus drawn by the transcript', () => {
  it('says it is still trying when the feed cannot be reached', () => {
    openFeed('chat-1')
    draw({ status: 'error' })
    expect(screen.getByText(/couldn’t reach this chat/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /retry/i })).not.toBeInTheDocument()
  })

  it('says why when the daemon refused the chat, and does not promise to keep trying', () => {
    openFeed('chat-1')
    failFeed('chat-1', "This chat's history could not be read")
    draw({ status: 'error' })
    expect(screen.getByText("This chat's history could not be read")).toBeInTheDocument()
    expect(screen.queryByText(/keeps trying/i)).not.toBeInTheDocument()
  })
})
