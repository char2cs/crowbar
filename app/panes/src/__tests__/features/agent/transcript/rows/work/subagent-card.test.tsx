import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { workedSeconds } from '@/features/agent/transcript/lib/layout/work-groups'
import { SubagentCard } from '@/features/agent/transcript/rows/work/subagent-card'
import { ledger, subagentSessionRows } from '@/__tests__/__fixtures__/transcript/ledger-rows'

vi.mock('@/features/agent/transcript/lib/layout/work-groups', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('@/features/agent/transcript/lib/layout/work-groups')>()
  return { ...actual, workedSeconds: vi.fn(actual.workedSeconds) }
})

function seed(chatId: string, rows: LedgerRow[]) {
  openFeed(chatId)
  for (const row of rows) applyFeedFrame(chatId, { type: 'row', row })
  applyFeedFrame(chatId, { type: 'ready', epoch: 'e1' })
}

const push = (row: LedgerRow) => act(() => void applyFeedFrame('chat-1', { type: 'row', row }))

beforeEach(() => chatStore.setState({ feeds: {}, expanded: {} }))

describe('SubagentCard', () => {
  it('symptom 8: a subagent card shows its child tool rows and its result', () => {
    const rows = subagentSessionRows()
    seed('id-1', rows)
    const spawn = rows.find((row) => row.kind === 'tool_call')!.body as { toolId: string }
    render(<SubagentCard chatId="id-1" id={`s:${spawn.toolId}`} />)
    const card = screen.getByTestId('agent-subagent-card')
    expect(card).toHaveAttribute('data-status', 'done')
    expect(card).toHaveTextContent('Read a.txt and echo')
    fireEvent.click(within(card).getByText('Read a.txt and echo'))
    fireEvent.click(within(card).getByRole('button', { name: /Worked for .*2 steps/ }))
    const tools = within(card).getAllByTestId('agent-activity-tool')
    expect(tools.map((tool) => tool.getAttribute('aria-label'))).toEqual([
      'Read a.txt',
      'Ran Print hi',
    ])
    expect(within(card).getByTestId('agent-subagent-result')).toHaveTextContent(
      'a.txt contains "alpha" (one line)',
    )
  })

  const scoutRunning = () => {
    const l = ledger()
    const turn = { turnId: 'turn-1', scope: 'sub-1' }
    const spawn = { toolId: 'c', phase: 'pre' as const, name: 'Agent', title: 'Scout' }
    seed('chat-1', [
      l.start('turn-1'),
      l.row('tool_call', { ...spawn, kind: 'subagent' }, { turnId: 'turn-1' }),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, turn),
      l.row('tool_call', { toolId: 'a', phase: 'post', name: 'Read', kind: 'read' }, turn),
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    fireEvent.click(screen.getByRole('button', { name: /Scout/ }))
    const group = within(screen.getByTestId('agent-work-group')).getAllByRole('button')[0]!
    return { group, stop: () => push(l.row('subagent', { phase: 'stop' }, turn)) }
  }

  it('shows a running subagent’s calls open, and folds that same block once it is done', () => {
    const { group, stop } = scoutRunning()
    expect(group).toHaveAttribute('aria-expanded', 'true')
    expect(group).toHaveTextContent('Working· 1 step')
    const call = screen.getByTestId('agent-activity-tool')

    stop()

    expect(group).toBeInTheDocument()
    expect(group).toHaveAttribute('aria-expanded', 'false')
    expect(group).toHaveTextContent('Worked for')
    expect(screen.getByTestId('agent-activity-tool')).toBe(call)
  })

  it('keeps a running block closed once it is closed by hand', () => {
    const { group, stop } = scoutRunning()

    fireEvent.click(group)
    expect(group).toHaveAttribute('aria-expanded', 'false')
    stop()
    expect(group).toHaveAttribute('aria-expanded', 'false')
  })

  it('keeps a block open past the finish once it is reopened by hand', () => {
    const { group, stop } = scoutRunning()

    fireEvent.click(group)
    fireEvent.click(group)
    stop()
    expect(group).toHaveAttribute('aria-expanded', 'true')
  })

  it.each([
    ['a call of the parent turn', { turnId: 'turn-1' }],
    ['a later call of its own', { turnId: 'turn-1', scope: 'sub-1' }],
  ])('leaves a folded group alone when %s lands', (_, where) => {
    const l = ledger()
    const turn = { turnId: 'turn-1', scope: 'sub-1' }
    const spawn = { toolId: 'c', phase: 'pre' as const, name: 'Agent', title: 'Scout' }
    const read = (toolId: string, phase: 'post' | 'fail', extra: typeof where) =>
      l.row('tool_call', { toolId, phase, name: 'Read', kind: 'read' }, extra)
    seed('chat-1', [
      l.start('turn-1'),
      l.row('tool_call', { ...spawn, kind: 'subagent' }, { turnId: 'turn-1' }),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, turn),
      read('a', 'post', turn),
      read('b', 'fail', turn),
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    fireEvent.click(screen.getByRole('button', { name: /Scout/ }))
    expect(screen.getByTestId('agent-work-group')).toHaveTextContent('1 step')
    vi.mocked(workedSeconds).mockClear()

    push(read('z', 'post', where))

    expect(workedSeconds).not.toHaveBeenCalled()
  })

  it('toggles from anywhere on its header, one button named by the subagent', () => {
    const rows = subagentSessionRows()
    seed('id-1', rows)
    const spawn = rows.find((row) => row.kind === 'tool_call')!.body as { toolId: string }
    render(<SubagentCard chatId="id-1" id={`s:${spawn.toolId}`} />)
    const card = screen.getByTestId('agent-subagent-card')
    const head = within(card).getByRole('button', { name: /Read a\.txt and echo/ })
    expect(within(card).getAllByRole('button')).toEqual([head])
    expect(head).toHaveAttribute('aria-expanded', 'false')
    fireEvent.click(head)
    expect(head).toHaveAttribute('aria-expanded', 'true')
    fireEvent.click(head)
    expect(within(card).queryByTestId('agent-subagent-result')).toBeNull()
  })

  it('derives the current action from the newest running child', () => {
    const l = ledger()
    const call = (toolId: string, phase: 'pre' | 'post', kind: string, target: string) =>
      l.row(
        'tool_call',
        { toolId, phase, name: kind, kind, target },
        { turnId: 'turn-1', scope: 'sub-1' },
      )
    seed('chat-1', [
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'c', phase: 'pre', name: 'Agent', kind: 'subagent', title: 'Scout' },
        { turnId: 'turn-1' },
      ),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, { turnId: 'turn-1', scope: 'sub-1' }),
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    const action = () => screen.getByTestId('agent-subagent-action')
    expect(action()).toHaveTextContent('Thinking…')
    push(call('a', 'pre', 'read', '/repo/Makefile'))
    expect(action()).toHaveTextContent('Reading /repo/Makefile')
    push(call('b', 'pre', 'search', 'test:'))
    expect(action()).toHaveTextContent('Searching for "test:"')
    push(call('b', 'post', 'search', 'test:'))
    expect(action()).toHaveTextContent('Reading /repo/Makefile')
    push(call('a', 'post', 'read', '/repo/Makefile'))
    expect(action()).toHaveTextContent('Searched "test:"')
  })

  it('shows Parent waiting while the parent addresses the subagent', () => {
    const l = ledger()
    const wait = (phase: 'pre' | 'post') =>
      l.row(
        'tool_call',
        { toolId: 'w', phase, name: 'wait', addressesScope: 'sub-1' },
        { turnId: 'turn-1' },
      )
    seed('chat-1', [
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'c', phase: 'pre', name: 'Agent', kind: 'subagent' },
        { turnId: 'turn-1' },
      ),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, { turnId: 'turn-1', scope: 'sub-1' }),
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    expect(screen.queryByText('Parent waiting…')).toBeNull()
    push(wait('pre'))
    expect(screen.getByText('Parent waiting…')).toBeInTheDocument()
    push(wait('post'))
    expect(screen.queryByText('Parent waiting…')).toBeNull()
  })

  it('says the tool uses and tokens it spent on its line once done', () => {
    const l = ledger()
    seed('chat-1', [
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'c', phase: 'pre', name: 'Agent', kind: 'subagent', title: 'Scout' },
        { turnId: 'turn-1' },
      ),
      l.row(
        'subagent',
        { phase: 'bound', spawnToolId: 'c', type: 'explore' },
        { turnId: 'turn-1', scope: 'sub-1' },
      ),
      l.row(
        'subagent',
        { phase: 'stop', usage: { tokens: 28_400, toolUses: 6 } },
        { turnId: 'turn-1', scope: 'sub-1' },
      ),
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    expect(screen.getByTestId('agent-subagent-card')).toHaveTextContent('explore')
    expect(screen.getByTestId('agent-subagent-card')).toHaveTextContent(
      '· 6 tool uses · 28k tokens',
    )
    expect(screen.getByTestId('agent-subagent-card').querySelector('.tool-glyph')).not.toBeNull()
  })

  it('reads a done subagent quietly and a stopped one with its own outcome', () => {
    const l = ledger()
    seed('chat-1', [
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'c', phase: 'pre', name: 'Agent', kind: 'subagent', title: 'Scout' },
        { turnId: 'turn-1' },
      ),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, { turnId: 'turn-1', scope: 'sub-1' }),
    ])
    const { container } = render(<SubagentCard chatId="chat-1" id="s:c" />)
    expect(container.querySelector('[data-flicker-spinner]')).not.toBeNull()
    push(l.row('runner_exited', { runnerId: 'r1', reason: 'stopped', exitCode: 0 }))
    expect(container.querySelector('[data-flicker-spinner]')).toBeNull()
    expect(container.querySelector('[data-outcome="stopped"]')).toHaveTextContent('Stopped')
  })

  it('says a cut result is a preview and offers the whole of it', () => {
    const l = ledger()
    const spawn = { toolId: 'c', phase: 'pre' as const, name: 'Agent', kind: 'subagent' }
    const turn = { turnId: 'turn-1', scope: 'sub-1' }
    seed('chat-1', [
      l.start('turn-1'),
      l.row('tool_call', spawn, { turnId: 'turn-1' }),
      l.row('subagent', { phase: 'bound', spawnToolId: 'c' }, turn),
      {
        ...l.row('subagent', { phase: 'result', spawnToolId: 'c', result: 'half of it' }, turn),
        trimmed: ['result'],
      },
    ])
    render(<SubagentCard chatId="chat-1" id="s:c" />)
    fireEvent.click(screen.getByTestId('agent-subagent-card').querySelector('.subagent-head')!)
    expect(screen.getByRole('button', { name: 'Show full result' })).toBeInTheDocument()
  })
})
