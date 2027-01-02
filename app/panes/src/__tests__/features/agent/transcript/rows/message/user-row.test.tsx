import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as feeds from '@/features/agent/stores/feed/chat-feed'
import { retryPrompt, sendPrompt } from '@/features/agent/stores/sending/prompt-sender'
import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import { applyFeedFrame } from '@/features/agent/stores/feed/feed-folds'
import { AgentTranscript } from '@/features/agent/transcript/agent-transcript'
import { ApiError } from '@/lib/errors/problem/api-error'
import * as errors from '@/lib/errors/report'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'

const rect = { top: 0, left: 0, right: 768, bottom: 800, width: 768, height: 800, x: 0, y: 0 }
const originalRect = HTMLElement.prototype.getBoundingClientRect

let submit: MockInstance<typeof commands.submitAgentPrompt>
const actions = { retry: vi.fn(), edit: vi.fn() }

beforeEach(() => {
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
  HTMLElement.prototype.getBoundingClientRect = function getBoundingClientRect() {
    return { ...rect, toJSON: () => rect } as DOMRect
  }
  localStorage.clear()
  submit = vi
    .spyOn(commands, 'submitAgentPrompt')
    .mockResolvedValue({ runnerId: 'r1', terminalSessionId: 'pty1' })
  vi.spyOn(feeds, 'attachFeed').mockReturnValue(() => {})
  vi.spyOn(errors, 'report').mockImplementation(() => {})
})

afterEach(() => {
  HTMLElement.prototype.getBoundingClientRect = originalRect
  vi.restoreAllMocks()
  for (const fn of Object.values(actions)) fn.mockReset()
})

function draw() {
  render(
    <AgentTranscript
      chatId="c1"
      providers={[]}
      status="live"
      working={false}
      onOpenTerminal={() => {}}
      promptActions={{ ...noRowActions, ...actions }}
    />,
  )
}

const rowOf = (requestId: string) => document.querySelector(`[data-row-id="p:${requestId}"]`)
const queuedId = () => chatStore.getState().sending.c1?.[0]?.requestId ?? ''

describe('UserRow', () => {
  it('shows the prompt in the same render as Enter', () => {
    seedFeed('c1', [])
    draw()

    act(() => void sendPrompt('w1', 'c1', { text: 'right away' }))

    expect(screen.getByText('right away')).toBeInTheDocument()
    expect(rowOf(queuedId())).toHaveAttribute('data-state', 'sending')
  })

  it.each([
    ['a typed first line', '# fix the bug\n\ndetails', 'fix the bug'],
    ['a line break inside it', 'fix the bug\nnow\n=======\n\ndetails', /fix the bug\s*now/],
  ])('renders the first turn with %s as a title', (_, text, name) => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', text), l.start('turn-0', 'r0')])
    draw()

    const title = screen.getByRole('heading', { level: 1, name })
    expect(title.closest('[data-first-turn]')).not.toBeNull()
    expect(screen.getByText('details').closest('h1')).toBeNull()
  })

  it('keeps the same row element from sending to settled', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0'), l.end('turn-0')])
    draw()
    act(() => void sendPrompt('w1', 'c1', { text: 'next please' }))
    const requestId = queuedId()
    const row = rowOf(requestId)
    expect(row).toHaveAttribute('data-state', 'sending')

    await act(async () => seedFeed('c1', [l.prompt(requestId, 'next please')]))
    expect(rowOf(requestId)).toBe(row)
    expect(row).toHaveAttribute('data-state', 'pending')

    act(() => seedFeed('c1', [l.start('turn-1', requestId), l.end('turn-1'), l.settle(requestId)]))
    expect(rowOf(requestId)).toBe(row)
    expect(row).not.toHaveAttribute('data-state')
    expect(screen.getAllByText('next please')).toHaveLength(1)
  })

  it('draws no row for a failed send; its text is back in the composer', async () => {
    seedFeed('c1', [])
    submit.mockRejectedValueOnce(new ApiError('model is unknown: invalid argument', 400))
    draw()
    act(() => void sendPrompt('w1', 'c1', { text: 'try me' }))
    const requestId = queuedId()
    await act(async () => {})

    expect(readDraft('c1')).toBe('try me')
    expect(rowOf(requestId)).toBeNull()
    expect(screen.queryByText('try me')).not.toBeInTheDocument()
  })

  it('a refused row offers Retry and Edit', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'try me'), l.settle('r1', false, 'not_acknowledged')])
    draw()

    fireEvent.click(screen.getByLabelText('Retry prompt'))
    expect(actions.retry).toHaveBeenCalledWith('r1')
    fireEvent.click(screen.getByLabelText('Edit prompt'))
    expect(actions.edit).toHaveBeenCalledWith('r1', 'try me')
    expect(screen.queryByLabelText('Cancel prompt')).not.toBeInTheDocument()
  })

  it('a prompt the lost session refused says so and offers Retry', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'hello?'), l.settle('r1', false, 'session_lost')])
    draw()

    expect(screen.getByText(/session was lost\. start a new conversation/i)).toBeInTheDocument()
    expect(screen.queryByText(/may already have/i)).not.toBeInTheDocument()
    fireEvent.click(screen.getByLabelText('Retry prompt'))
    expect(actions.retry).toHaveBeenCalledWith('r1')
  })

  it('a prompt Stop ended is not said to be one the provider never took', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'try me'), l.settle('r1', false, 'stopped')])
    draw()

    expect(screen.getByText(/stopped before it was answered/i)).toBeInTheDocument()
    expect(screen.queryByText(/never took this prompt/i)).not.toBeInTheDocument()
    fireEvent.click(screen.getByLabelText('Retry prompt'))
    expect(actions.retry).toHaveBeenCalledWith('r1')
  })

  it('a prompt whose agent never started stays, sendable, without a second explanation', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'try me'), l.settle('r1', false, 'not_started')])
    draw()

    expect(screen.getByText('try me')).toBeInTheDocument()
    expect(screen.queryByText(/never took this prompt|retry sends it again/i)).toBeNull()
    fireEvent.click(screen.getByLabelText('Retry prompt'))
    expect(actions.retry).toHaveBeenCalledWith('r1')
    expect(screen.getByLabelText('Edit prompt')).toBeInTheDocument()
  })

  it('a command the CLI ran itself says it ran in the terminal, with no Retry', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', '/context'), l.settle('r1', true, 'provider_builtin')])
    draw()

    expect(screen.getByText(/ran in the terminal/i)).toBeInTheDocument()
    expect(screen.queryByLabelText('Retry prompt')).not.toBeInTheDocument()
  })

  it('drops Retry from a refused row once its retry is on the way', () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'hello?'), l.settle('r1', false, 'not_acknowledged')])
    submit.mockReturnValue(new Promise(() => {}))
    draw()
    expect(screen.getByLabelText('Retry prompt')).toBeInTheDocument()

    act(() => retryPrompt('w1', 'c1', 'r1'))

    expect(rowOf('r1')).not.toBeNull()
    expect(screen.queryByLabelText('Retry prompt')).not.toBeInTheDocument()
  })

  it('a refused prompt whose retry landed says nothing more and offers no Retry', async () => {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'hello?'), l.settle('r1', false, 'not_acknowledged')])
    draw()

    await act(async () => retryPrompt('w1', 'c1', 'r1'))
    const retryId = submit.mock.calls[0]![0].clientRequestId
    expect(submit.mock.calls[0]![0].retryOf).toBe('r1')
    act(() => applyFeedFrame('c1', { type: 'row', row: l.prompt(retryId, 'hello?', 'r1') }))

    expect(chatStore.getState().sending.c1 ?? []).toHaveLength(0)
    expect(screen.queryByText(/never took this prompt/i)).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Retry prompt')).not.toBeInTheDocument()
  })

  it('offers no second Retry while nobody knows if the first arrived', async () => {
    submit.mockRejectedValueOnce(new TypeError('Failed to fetch'))
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r1', 'hello?'), l.settle('r1', false, 'not_acknowledged')])
    draw()

    await act(async () => retryPrompt('w1', 'c1', 'r1'))

    expect(screen.queryByLabelText('Retry prompt')).not.toBeInTheDocument()
  })
})
