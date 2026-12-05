import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/chat-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed-folds'
import { TranscriptRow } from '@/features/agent/transcript/rows/transcript-row'
import { ledger } from '@/__tests__/__fixtures__/ledger-rows'
import { noRowActions } from '@/__tests__/__fixtures__/row-actions'

function seed(rows: LedgerRow[]) {
  openFeed('chat-1')
  for (const row of rows) applyFeedFrame('chat-1', { type: 'row', row })
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
}

const draw = (id: string) =>
  render(<TranscriptRow actions={noRowActions} chatId="chat-1" id={id} providers={[]} />)

beforeEach(() => chatStore.setState({ feeds: {}, expanded: {} }))
afterEach(() => vi.restoreAllMocks())

describe('ToolPayload', () => {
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
