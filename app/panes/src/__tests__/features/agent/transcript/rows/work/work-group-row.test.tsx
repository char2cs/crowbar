import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { ChatWorkingLine } from '@/features/agent/chat/dock/chat-working-line'
import { openFeed } from '@/features/agent/stores/feed/feed-folds'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { drawTranscript } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { rect } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work/work-group-row'

const UNTIL = '2026-10-01T12:00:06.000Z'

const originalRect = HTMLElement.prototype.getBoundingClientRect

afterEach(() => {
  HTMLElement.prototype.getBoundingClientRect = originalRect
})

beforeEach(() => {
  HTMLElement.prototype.getBoundingClientRect = () => ({ ...rect, toJSON: () => rect }) as DOMRect
  resetChatStore()
  openFeed('chat-1')
  const l = ledger()
  seedFeed('chat-1', [
    l.start('turn-1'),
    l.tool('turn-1', 'a', 'pre'),
    l.tool('turn-1', 'a', 'post'),
    l.tool('turn-1', 'b', 'pre'),
    l.tool('turn-1', 'b', 'post'),
    l.text('turn-1', 'm1', 0, 'Done.', true),
  ])
})

describe('WorkGroupRow', () => {
  it('names the time and step count and mounts the calls only once opened', () => {
    render(<WorkGroupRow chatId="chat-1" id="g:t:a" members={['t:a', 't:b']} until={UNTIL} />)
    const toggle = screen.getByRole('button', { name: /Worked for 4s.*2 steps/ })
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryAllByTestId('agent-activity-tool')).toHaveLength(0)

    fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getAllByTestId('agent-activity-tool')).toHaveLength(2)

    fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.getAllByTestId('agent-activity-tool')).toHaveLength(2)
  })

  it('does not mount its calls again for a block that is closed when drawn', () => {
    const row = <WorkGroupRow chatId="chat-1" id="g:t:a" members={['t:a', 't:b']} until={UNTIL} />
    const first = render(row)
    fireEvent.click(screen.getByRole('button'))
    fireEvent.click(screen.getByRole('button'))
    first.unmount()

    render(row)

    expect(screen.getByRole('button')).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryAllByTestId('agent-activity-tool')).toHaveLength(0)
  })

  it('reads as working while one of its calls is still running', () => {
    resetChatStore()
    const l = ledger()
    seedFeed('chat-1', [
      l.start('turn-1'),
      l.tool('turn-1', 'a', 'pre'),
      l.tool('turn-1', 'b', 'pre'),
      l.tool('turn-1', 'b', 'post'),
      l.text('turn-1', 'm1', 0, 'Meanwhile.', true),
    ])
    render(<WorkGroupRow chatId="chat-1" id="g:t:a" members={['t:a', 't:b']} until={UNTIL} />)
    expect(screen.getByRole('button')).toHaveTextContent('Working· 2 steps')
    expect(screen.queryByText(/Worked for/)).toBeNull()

    act(() => seedFeed('chat-1', [l.tool('turn-1', 'a', 'post')]))
    expect(screen.getByRole('button')).toHaveTextContent(/Worked for .*· 2 steps/)
  })

  it.each([
    [['t:a'], undefined, /· 1 step$/],
    [['t:a', 't:b'], undefined, /· 2 steps$/],
    [
      ['t:a', 't:b'],
      { steps: 9_998, since: '2026-10-01T11:59:06.000Z' },
      /Worked for 1m 00s.*· 10000 steps$/,
    ],
  ])('counts the steps of %j after %j', (members, before, name) => {
    render(
      <WorkGroupRow chatId="chat-1" id="g:t:a" members={members} before={before} until={UNTIL} />,
    )
    expect(screen.getByRole('button', { name })).toBeInTheDocument()
  })
})

function liveTurn() {
  resetChatStore()
  const l = ledger()
  const call = (toolId: string, phase: 'pre' | 'post' | 'fail') =>
    l.row(
      'tool_call',
      { toolId, phase, kind: 'execute', target: `run ${toolId}`, output: `out ${toolId}` },
      { turnId: 'turn-1' },
    )
  const push = (...rows: LedgerRow[]) => act(() => seedFeed('chat-1', rows))
  seedFeed('chat-1', [l.prompt('r1', 'go'), l.start('turn-1', 'r1'), call('c1', 'pre')])
  drawTranscript({ working: true, tail: <ChatWorkingLine chatId="chat-1" /> })
  return { l, call, push }
}

const liveToggle = () => screen.getByRole('button', { name: /Working for/ })
describe('a block opened from the live line', () => {
  it('does not hand its mounted calls on to the next live block', () => {
    const { call, push } = liveTurn()
    fireEvent.click(liveToggle())
    fireEvent.click(liveToggle())

    push(call('c1', 'fail'), call('c2', 'pre'))

    const strip = within(screen.getByTestId('agent-activity-strip'))
    expect(strip.queryAllByTestId('agent-activity-tool')).toHaveLength(0)
  })

  it('is not mounted again by a live line that finds it closed', () => {
    const { push, call } = liveTurn()
    fireEvent.click(liveToggle())
    fireEvent.click(liveToggle())
    cleanup()

    drawTranscript({ working: true, tail: <ChatWorkingLine chatId="chat-1" /> })
    push(call('c1', 'post'))

    expect(liveToggle()).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryAllByTestId('agent-activity-tool')).toHaveLength(0)
  })

  it('is still open in the ledger, with the row opened inside it', () => {
    const { l, call, push } = liveTurn()
    push(call('c1', 'post'))
    fireEvent.click(liveToggle())
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))

    push(l.text('turn-1', 'm1', 0, 'Done.'))

    expect(screen.getByRole('button', { name: /Worked for/ })).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    expect(screen.getByRole('button', { name: 'Show tool details' })).toHaveAttribute(
      'aria-expanded',
      'true',
    )
    expect(screen.getByTestId('agent-tool-short-output')).toHaveTextContent('out c1')
  })
})

describe('the live header giving way to the ledger header', () => {
  const ledgerRow = () => screen.getByTestId('agent-work-group')

  it('marks the row that takes over from the live line until it has played', () => {
    const { l, call, push } = liveTurn()
    push(call('c1', 'post'))

    push(l.text('turn-1', 'm1', 0, 'Done.'))

    expect(ledgerRow()).toHaveAttribute('data-handover')
    const header = within(ledgerRow()).getByRole('button', { name: /Worked for/ })
    fireEvent(header, new Event('webkitAnimationEnd', { bubbles: true }))
    expect(ledgerRow()).not.toHaveAttribute('data-handover')
  })

  it('leaves a block that was already finished alone', () => {
    resetChatStore()
    const l = ledger()
    seedFeed('chat-1', [
      l.start('turn-1'),
      l.tool('turn-1', 'a', 'pre'),
      l.tool('turn-1', 'a', 'post'),
      l.text('turn-1', 'm1', 0, 'Done.', true),
      l.end('turn-1'),
    ])
    drawTranscript({ working: false })

    expect(ledgerRow()).not.toHaveAttribute('data-handover')
  })
})
