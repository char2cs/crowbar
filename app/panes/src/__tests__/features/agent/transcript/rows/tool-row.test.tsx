import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow, ToolCallBody } from '@/features/agent/api/chat-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed-folds'
import { TranscriptRow } from '@/features/agent/transcript/rows/transcript-row'

import { ledger } from '@/__tests__/__fixtures__/ledger-rows'
import { noRowActions } from '@/__tests__/__fixtures__/row-actions'

const actions = noRowActions

function seed(rows: LedgerRow[]) {
  openFeed('chat-1')
  for (const row of rows) applyFeedFrame('chat-1', { type: 'row', row })
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
}

const draw = (id: string) =>
  render(<TranscriptRow actions={actions} chatId="chat-1" id={id} providers={[]} />)
const push = (row: LedgerRow) => act(() => void applyFeedFrame('chat-1', { type: 'row', row }))
const status = () => document.querySelector('[data-status]')?.getAttribute('data-status')

beforeEach(() => chatStore.setState({ feeds: {}, expanded: {} }))
afterEach(() => vi.restoreAllMocks())

describe('ToolRow', () => {
  it('stays open when the row is drawn again somewhere else', () => {
    const l = ledger()
    seed([
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'tool-1', phase: 'post', kind: 'execute', target: 'ls', output: 'a.ts' },
        { turnId: 'turn-1' },
      ),
    ])
    const first = draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    first.unmount()
    draw('t:tool-1')
    expect(screen.getByTestId('agent-tool-short-output')).toHaveTextContent('a.ts')
  })

  it('reads as running, then as done, with the duration in a tooltip and not on the line', async () => {
    const l = ledger()
    seed([
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'tool-1', phase: 'pre', name: 'Bash', kind: 'execute', target: 'make test' },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    expect(status()).toBe('running')
    expect(screen.getByText('Running')).toBeInTheDocument()
    expect(screen.getByText('make test')).toBeInTheDocument()
    act(
      () =>
        void applyFeedFrame('chat-1', {
          type: 'row',
          row: l.row(
            'tool_call',
            { toolId: 'tool-1', phase: 'post', durationMs: 1500 },
            { turnId: 'turn-1' },
          ),
        }),
    )
    expect(status()).toBe('ok')
    expect(screen.getByText('Ran')).toBeInTheDocument()
    expect(screen.queryByText('1.5s')).toBeNull()
    const summary = screen.getByTestId('agent-tool-label').parentElement as HTMLElement
    expect(summary).not.toHaveAttribute('title')
    fireEvent.pointerEnter(summary)
    fireEvent.mouseEnter(summary)
    fireEvent.mouseMove(summary)
    fireEvent.pointerMove(summary)
    expect(
      await screen.findByText('1.5s', { selector: '[data-slot="tooltip-content"]' }),
    ).toBeInTheDocument()
  })

  it('gives running a spinner, ok a check, and each failure its own outcome', () => {
    const l = ledger()
    const call = (toolId: string, extra: Pick<ToolCallBody, 'phase'> & Partial<ToolCallBody>) =>
      l.row(
        'tool_call',
        { toolId, name: 'Bash', kind: 'execute', target: 'ls', ...extra },
        { turnId: 'turn-1' },
      )
    seed([
      l.start('turn-1'),
      call('run', { phase: 'pre' }),
      call('ok', { phase: 'post' }),
      call('bad', { phase: 'fail', error: 'boom' }),
      call('cut', { phase: 'fail', interrupted: true }),
      call('lost', { phase: 'pre' }),
    ])
    push(l.end('turn-1'))
    const row = (id: string) => {
      const view = render(
        <TranscriptRow actions={actions} chatId="chat-1" id={`t:${id}`} providers={[]} />,
      )
      const el = view.container
      return {
        spinner: el.querySelector('[data-flicker-spinner]'),
        glyph: el.querySelector('.tool-glyph'),
        outcome: el.querySelector('[data-outcome]')?.getAttribute('data-outcome'),
        text: el.querySelector('[data-outcome]')?.textContent,
      }
    }
    expect(row('ok')).toMatchObject({ spinner: null, outcome: undefined })
    expect(row('ok').glyph).not.toBeNull()
    expect(row('bad')).toMatchObject({ outcome: 'failed', text: 'Failed' })
    expect(row('cut')).toMatchObject({ outcome: 'stopped', text: 'Stopped' })
    expect(row('lost')).toMatchObject({ outcome: 'unavailable', text: 'Result unavailable' })
  })

  it('shows a live spinner only while the call runs', () => {
    const l = ledger()
    seed([
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'tool-1', phase: 'pre', name: 'Bash', kind: 'execute', target: 'ls' },
        { turnId: 'turn-1' },
      ),
    ])
    const { container } = draw('t:tool-1')
    expect(container.querySelector('[data-flicker-spinner]')).not.toBeNull()
    push(l.end('turn-1'))
    expect(container.querySelector('[data-flicker-spinner]')).toBeNull()
  })

  it('says a path outside the workspace whole, with its line, and paints no native tooltip', () => {
    const l = ledger()
    seed([
      l.row(
        'tool_call',
        {
          toolId: 'tool-1',
          phase: 'post',
          kind: 'read',
          locations: [{ path: '/a/b/c/d/e.ts', line: 4 }],
        },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    expect(screen.getByText('/a/b/c/d/e.ts L4')).not.toHaveAttribute('title')
    expect(document.querySelector('[title]')).toBeNull()
  })

  it('reads Result unavailable for a tool its turn abandoned', () => {
    const l = ledger()
    seed([l.start('turn-1'), l.tool('turn-1', 'tool-1', 'pre'), l.end('turn-1')])
    draw('t:tool-1')
    expect(status()).toBe('abandoned')
    expect(screen.getByText('Result unavailable')).toBeInTheDocument()
  })

  const edit = (diff: string) => ({
    toolId: 'tool-1',
    phase: 'post' as const,
    name: 'Edit',
    kind: 'edit',
    target: '/repo/README.md',
    diff,
  })
  const lines = (count: number) => Array.from({ length: count }, (_, i) => `+line ${i}`).join('\n')

  it('keeps an edit’s diff and its +/− count off the line until it is opened', () => {
    const l = ledger()
    seed([l.row('tool_call', edit(`@@ -0,0 +1,2 @@\n${lines(2)}`), { turnId: 'turn-1' })])
    draw('t:tool-1')
    expect(screen.queryByTestId('agent-tool-diff')).toBeNull()
    expect(screen.queryByText('+2 −0')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(screen.getByTestId('agent-tool-diff')).toBeInTheDocument()
  })

  it('says an opened edit’s diff is a preview, and keeps its unreliable count off the hover', () => {
    const l = ledger()
    const cut = {
      ...l.row('tool_call', edit(`@@ -0,0 +1,2 @@\n${lines(2)}`), { turnId: 'turn-1' }),
    }
    seed([{ ...cut, trimmed: ['diff'] }])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(screen.getByRole('button', { name: 'Show full diff' })).toBeInTheDocument()
    expect(screen.getByTestId('agent-tool-label').closest('[title]')).toBeNull()
  })

  it('shows no preview note on a diff that came whole', () => {
    const l = ledger()
    seed([l.row('tool_call', edit(`@@ -0,0 +1,2 @@\n${lines(2)}`), { turnId: 'turn-1' })])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(screen.queryByText(/Preview only/)).toBeNull()
  })

  it('keeps a finished call’s output behind its chevron, colour codes stripped', () => {
    const l = ledger()
    const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', target: 'ls' }
    const output = 'one\n\u001b[32mtwo\u001b[0m'
    seed([l.row('tool_call', { ...call, phase: 'post', output }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    expect(screen.queryByTestId('agent-tool-short-output')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(screen.getByTestId('agent-tool-short-output').textContent).toBe('one\ntwo')
  })

  it('lets the reader select a call’s output but not the row chrome', () => {
    const l = ledger()
    const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', target: 'ls' }
    seed([l.row('tool_call', { ...call, phase: 'post', output: 'one' }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(
      screen.getByTestId('agent-tool-short-output').closest('[data-selectable]'),
    ).not.toBeNull()
    expect(screen.getByTestId('agent-tool-label').closest('[data-selectable]')).toBeNull()
    expect(
      screen.getByRole('button', { name: 'Show tool details' }).closest('[data-selectable]'),
    ).toBeNull()
  })

  it('keeps a failed tool’s error behind its chevron, the pill saying Failed', () => {
    const l = ledger()
    const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', target: 'cat missing.txt' }
    seed([
      l.row(
        'tool_call',
        { ...call, phase: 'fail', error: 'cat: missing.txt: No such file\nexit status 1' },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    expect(status()).toBe('error')
    expect(screen.getByText('Failed')).toBeInTheDocument()
    expect(screen.queryByText(/No such file|exit status/)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(screen.getByText(/No such file/)).toBeInTheDocument()
  })

  it('shows no exit chip or command line for a non-zero exit', () => {
    const l = ledger()
    const call = {
      toolId: 'tool-1',
      name: 'Bash',
      kind: 'execute',
      title: 'Find x',
      target: 'grep x y',
    }
    seed([
      l.row(
        'tool_call',
        { ...call, phase: 'post', status: 'ok', exitCode: 1, resultRef: 'sha256:out' },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    expect(status()).toBe('ok')
    expect(screen.queryByText('exit 1')).toBeNull()
    expect(screen.queryByText('$ grep x y')).toBeNull()
  })

  it('reads Stopped for a tool an interrupt cut off', () => {
    const l = ledger()
    const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', target: 'sleep 9' }
    seed([l.row('tool_call', { ...call, phase: 'fail', interrupted: true }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    expect(status()).toBe('interrupted')
    expect(screen.getByText('Stopped')).toBeInTheDocument()
  })

  it('names an MCP server as the noun of its row', () => {
    const l = ledger()
    const call = { toolId: 'tool-1', kind: 'mcp', name: 'mcp__echo__shout', mcpServer: 'echo' }
    seed([l.row('tool_call', { ...call, mcpTool: 'shout', phase: 'post' }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    expect(screen.getByTestId('agent-mcp-server')).toHaveTextContent('echo')
    expect(screen.getByTestId('agent-tool-label')).toHaveTextContent('echo · shout')
  })

  const denials = {
    'denied by the person': {
      resolution: 'answered',
      optionIds: ['deny'],
      note: 'Denied',
      look: 'denied',
    },
    'refused by the daemon': {
      resolution: 'refused',
      optionIds: [],
      note: 'Timed out',
      look: 'unavailable',
    },
  } as const
  it.each(Object.entries(denials))(
    'reads a tool %s as denied, not ran',
    (_, { note, look, ...answer }) => {
      const l = ledger()
      const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', target: 'echo deny' }
      seed([
        l.start('turn-1'),
        l.row('tool_call', { ...call, phase: 'pre' }, { turnId: 'turn-1' }),
        l.row(
          'ask',
          {
            askId: 'q1',
            event: 'permission',
            kind: 'tool_permission',
            toolId: 'tool-1',
            answerable: true,
            options: [
              { id: 'allow', kind: 'allow' },
              { id: 'deny', kind: 'deny' },
            ],
          },
          { turnId: 'turn-1' },
        ),
        l.row('ask_resolved', { askId: 'q1', ...answer, optionIds: [...answer.optionIds] }),
        l.end('turn-1'),
      ])
      draw('t:tool-1')
      expect(status()).toBe('declined')
      expect(screen.getByTestId('agent-tool-ask-note')).toHaveTextContent(note)
      expect(screen.getAllByText(/Denied|Timed out/)).toHaveLength(1)
      expect(document.querySelector(`[data-outcome="${look}"]`)).not.toBeNull()
      expect(screen.queryByText('Ran')).toBeNull()
    },
  )

  it('marks the bound tool row awaiting approval and replaces the ask with a one-line note once resolved', () => {
    const l = ledger()
    const reveal = vi.spyOn(HTMLElement.prototype, 'scrollIntoView').mockImplementation(() => {})
    const started = l.start('turn-1')
    const call = l.row(
      'tool_call',
      { toolId: 'tool-1', phase: 'pre', name: 'Bash', kind: 'execute', target: 'ls' },
      { turnId: 'turn-1' },
    )
    const ask = l.row(
      'ask',
      {
        askId: 'q1',
        event: 'permission',
        kind: 'tool_permission',
        toolId: 'tool-1',
        answerable: true,
        options: [{ id: 'once', kind: 'allow', label: 'Allow once' }],
      },
      { turnId: 'turn-1' },
    )
    seed([started, call, ask])
    expect(chatStore.getState().feeds['chat-1']?.order).toEqual(['t:tool-1'])
    draw('t:tool-1')
    expect(status()).toBe('awaiting_approval')
    expect(screen.getByText('Needs your answer')).toBeInTheDocument()
    expect(screen.getByTestId('agent-tool-label')).toHaveTextContent(/^Running/)
    expect(reveal).toHaveBeenCalled()
    act(
      () =>
        void applyFeedFrame('chat-1', {
          type: 'row',
          row: l.row('ask_resolved', { askId: 'q1', resolution: 'answered', optionIds: ['once'] }),
        }),
    )
    expect(status()).toBe('running')
    expect(screen.getByTestId('agent-tool-ask-note')).toHaveTextContent(/^Allowed$/)
    expect(chatStore.getState().feeds['chat-1']?.order).toEqual(['t:tool-1'])
  })

  it('says a permission nobody answered in time on its call', () => {
    const l = ledger()
    seed([
      l.start('turn-1'),
      l.row(
        'tool_call',
        { toolId: 'tool-1', phase: 'pre', name: 'Bash', kind: 'execute', target: 'ls' },
        { turnId: 'turn-1' },
      ),
      l.row(
        'ask',
        {
          askId: 'q1',
          event: 'permission',
          kind: 'tool_permission',
          toolId: 'tool-1',
          answerable: true,
        },
        { turnId: 'turn-1' },
      ),
      l.row('ask_resolved', { askId: 'q1', resolution: 'refused', optionIds: [] }),
    ])
    draw('t:tool-1')
    expect(screen.getByTestId('agent-tool-ask-note')).toHaveTextContent('Timed out')
  })

  it('reads a stopped turn’s running call as stopped, an ended one’s as unavailable', () => {
    const l = ledger()
    const call = (toolId: string, turnId: string) =>
      l.row(
        'tool_call',
        { toolId, phase: 'pre', name: 'Bash', kind: 'execute', target: 'ls' },
        { turnId },
      )
    seed([
      l.start('turn-1'),
      call('tool-1', 'turn-1'),
      l.row('turn_ended', { status: 'interrupted', reason: 'stopped' }, { turnId: 'turn-1' }),
      l.start('turn-2'),
      call('tool-2', 'turn-2'),
      l.end('turn-2'),
    ])
    draw('t:tool-1')
    expect(status()).toBe('interrupted')
    expect(screen.getByText('Stopped')).toBeInTheDocument()
    expect(chatStore.getState().feeds['chat-1']?.items.get('t:tool-2')).toMatchObject({
      status: 'abandoned',
    })
  })

  it('reads its request and result by blob ref only once opened', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (input) =>
        String(input).includes(encodeURIComponent('sha256:in-ls'))
          ? new Response('{"command":"ls"}')
          : new Response('gone', { status: 404 }),
      )
    const l = ledger()
    seed([
      l.row(
        'tool_call',
        {
          toolId: 'tool-1',
          phase: 'post',
          name: 'Bash',
          inputRef: 'sha256:in-ls',
          resultRef: 'sha256:out-ls',
        },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    expect(fetchSpy).not.toHaveBeenCalled()
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(await screen.findByText('command: ls')).toBeInTheDocument()
    expect(await screen.findByText('No longer available')).toBeInTheDocument()
    expect(String(fetchSpy.mock.calls[0]?.[0])).toContain('/v0/chats/chat-1/blobs/sha256%3Ain-ls')
  })

  it('shows a result’s output as its own lines, without escapes or terminal colour codes', async () => {
    const result = {
      stdout: '\u001b[31mred\u001b[0m\n2',
      stderr: '',
      file: { lines: 2, text: 'a\n  b' },
    }
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) =>
      String(input).includes(encodeURIComponent('sha256:out-colour'))
        ? new Response(JSON.stringify(result))
        : new Response(JSON.stringify('Exit code 3\n\u001b[1;32mgreen\u001b[0m')),
    )
    const l = ledger()
    const call = {
      toolId: 'tool-1',
      name: 'Bash',
      inputRef: 'sha256:in-colour',
      resultRef: 'sha256:out-colour',
    }
    seed([l.row('tool_call', { ...call, phase: 'post' }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect((await screen.findByText(/Exit code 3/)).textContent).toBe('Exit code 3\ngreen')
    expect((await screen.findByText(/stdout/)).textContent).toBe(
      'stdout: |\n  red\n  2\nstderr: ""\nfile:\n  lines: 2\n  text: |\n    a\n      b',
    )
  })

  it('adds the Result side when its ref lands while the panel is open', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) =>
      String(input).includes(encodeURIComponent('sha256:out-late'))
        ? new Response('done')
        : new Response('{"command":"ls"}'),
    )
    const l = ledger()
    const call = { toolId: 'tool-1', name: 'Bash', kind: 'execute', inputRef: 'sha256:in-late' }
    seed([l.start('turn-1'), l.row('tool_call', { ...call, phase: 'pre' }, { turnId: 'turn-1' })])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    expect(await screen.findByText('command: ls')).toBeInTheDocument()
    expect(screen.queryByText('Result')).toBeNull()

    act(
      () =>
        void applyFeedFrame('chat-1', {
          type: 'row',
          row: l.row(
            'tool_call',
            { ...call, phase: 'post', resultRef: 'sha256:out-late' },
            { turnId: 'turn-1' },
          ),
        }),
    )

    expect(screen.getByText('Result')).toBeInTheDocument()
    expect(await screen.findByText('done')).toBeInTheDocument()
  })

  it('draws a payload it has already read as soon as the row is drawn again', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async () => new Response('seen before'))
    const l = ledger()
    const call = { toolId: 'tool-1', phase: 'post' as const, inputRef: 'sha256:again' }
    seed([l.row('tool_call', { ...call, name: 'Bash' }, { turnId: 'turn-1' })])
    const first = draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    await screen.findByText('seen before')
    first.unmount()

    draw('t:tool-1')

    expect(screen.getByText('seen before')).toBeInTheDocument()
    expect(fetchSpy).toHaveBeenCalledOnce()
  })

  it('offers a retry, not "No longer available", when a read fails for another reason', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(new Response('', { status: 503 }))
      .mockResolvedValueOnce(new Response('second time'))
    const l = ledger()
    seed([
      l.row(
        'tool_call',
        { toolId: 'tool-1', phase: 'post', name: 'Bash', inputRef: 'sha256:in-retry' },
        { turnId: 'turn-1' },
      ),
    ])
    draw('t:tool-1')
    fireEvent.click(screen.getByRole('button', { name: 'Show tool details' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Try again' }))

    expect(await screen.findByText('second time')).toBeInTheDocument()
    expect(screen.queryByText('No longer available')).toBeNull()
    expect(fetchSpy).toHaveBeenCalledTimes(2)
  })
})

describe('AskRow', () => {
  it('records a resolved ask and draws nothing while it is pending', () => {
    const l = ledger()
    seed([
      l.row(
        'ask',
        {
          askId: 'q1',
          event: 'permission',
          kind: 'tool_permission',
          toolName: 'Bash',
          answerable: true,
          options: [{ id: 'y', kind: 'allow' }],
        },
        { turnId: 'turn-1' },
      ),
    ])
    const { container } = draw('a:q1')
    expect(container).toBeEmptyDOMElement()
    const row = l.row('ask_resolved', { askId: 'q1', resolution: 'answered', optionIds: ['y'] })
    act(() => void applyFeedFrame('chat-1', { type: 'row', row }))
    expect(screen.getByTestId('agent-turn-choices')).toHaveTextContent('Bash · Allow')
  })
})
