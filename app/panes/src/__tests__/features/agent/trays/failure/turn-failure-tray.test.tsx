import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { applyFeedFrame, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { AgentSelectionPicker } from '@/features/agent/controls/model/agent-selection-picker'
import { TopTray } from '@/features/agent/trays/top-tray'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'
import { provider, resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'

function seed(rows: LedgerRow[]) {
  openFeed('chat-1')
  for (const row of rows) applyFeedFrame('chat-1', { type: 'row', row })
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
}

function show(providers = [provider('fake', 'Provider A')], actions = noRowActions) {
  return render(
    <TopTray
      wsId="ws"
      chatId="chat-1"
      plan={undefined}
      providers={providers}
      actions={actions}
      onEdit={() => {}}
    />,
  )
}

const failed = (kind?: string, from = ledger()) => [
  from.row(
    'user_message',
    { requestId: 'r1', text: 'hi', origin: 'crowbar' },
    { turnId: 'turn-1' },
  ),
  from.start('turn-1', 'r1'),
  from.row(
    'turn_failed',
    { reason: 'provider words', detail: 'provider detail 429', kind },
    { turnId: 'turn-1' },
  ),
]

beforeEach(() => resetChatStore())

describe('the stopped turn’s notice', () => {
  it('says a usage limit in two plain lines with Switch model, and no code or raw text', () => {
    seed(failed('limit'))
    show([provider('fake', 'Provider A', { modelSelect: true, models: ['model-a'] })])

    expect(screen.getByTestId('agent-failed-reason')).toHaveTextContent('Usage limit reached')
    expect(screen.getByTestId('agent-failed-hint')).toHaveTextContent(
      'Another model can keep going now.',
    )
    expect(screen.getByRole('button', { name: 'Switch model' })).toBeInTheDocument()
    expect(screen.queryByText(/429|provider words/)).toBeNull()
    expect(screen.queryByRole('button', { name: /details|open terminal/i })).toBeNull()
  })

  it('opens the footer’s model picker from Switch model', () => {
    seed(failed('limit'))
    const providers = [provider('fake', 'Provider A', { modelSelect: true, models: ['model-a'] })]
    render(
      <AgentSelectionPicker
        provider={providers[0]}
        providers={providers}
        model="model-a"
        effort=""
        permission={{ wsId: 'ws-1', chatId: 'chat-1' }}
        onSelectionChange={() => {}}
      />,
    )
    show(providers)
    const trigger = screen.getByRole('button', { name: /Agent:/ })
    expect(trigger).toHaveAttribute('aria-expanded', 'false')
    fireEvent.click(screen.getByRole('button', { name: 'Switch model' }))
    expect(trigger).toHaveAttribute('aria-expanded', 'true')
  })

  it('offers no Switch model where no provider has a model to pick', () => {
    seed(failed('limit'))
    show()
    expect(screen.queryByRole('button', { name: 'Switch model' })).toBeNull()
  })

  it('names the provider a signed-out person must sign in to, and opens its terminal', () => {
    seed(failed('auth'))
    const actions = { ...noRowActions, openTerminal: vi.fn() }
    show([provider('fake', 'Provider A')], actions)

    expect(screen.getByTestId('agent-failed-reason')).toHaveTextContent('Signed out of')
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(actions.openTerminal).toHaveBeenCalled()
  })

  it('words a provider fault plainly and retries the prompt once', () => {
    seed(failed())
    const actions = { ...noRowActions, retry: vi.fn() }
    show([provider('fake', 'Provider A')], actions)

    expect(screen.getByTestId('agent-failed-reason')).toHaveTextContent(
      'Provider A had a problem on its side',
    )
    expect(screen.queryByText(/provider words|provider detail/)).toBeNull()
    const retry = screen.getByRole('button', { name: 'Retry' })
    fireEvent.click(retry)
    fireEvent.click(retry)
    expect(actions.retry).toHaveBeenCalledTimes(1)
    expect(actions.retry).toHaveBeenCalledWith('r1')
  })

  const stoppedTurn = (l: ReturnType<typeof ledger>) => [
    l.row('user_message', { requestId: 'r1', text: 'x', origin: 'crowbar' }, { turnId: 't1' }),
    l.start('t1', 'r1'),
    l.row('turn_ended', { status: 'interrupted', reason: 'stopped' }, { turnId: 't1' }),
  ]

  it.each([
    {
      name: 'goes once a later prompt is sent or on its way',
      rows: (l: ReturnType<typeof ledger>) => [...failed(undefined, l), l.prompt('r2', 'again')],
    },
    { name: 'has nothing to say about a turn the person stopped', rows: stoppedTurn },
  ])('$name', ({ rows }) => {
    seed(rows(ledger()))
    const { container } = show()
    expect(container).toBeEmptyDOMElement()
  })

  it('offers a new conversation on a lost session', () => {
    seed([ledger().row('session_lost', { provider: 'acme', sessionId: 'S1', reason: 'x' })])
    const actions = { ...noRowActions, newConversation: vi.fn() }
    show([provider('fake', 'Provider A')], actions)
    fireEvent.click(screen.getByRole('button', { name: 'New conversation' }))
    expect(actions.newConversation).toHaveBeenCalled()
  })
})
