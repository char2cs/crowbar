import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { dropFeed } from '@/features/agent/stores/feed/feed-folds'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import { showUnanswered } from '@/features/agent/stores/sending/unanswered/unanswered'
import { TopTray } from '@/features/agent/trays/top-tray'

const rest = { wsId: 'ws', chatId: 'chat-1', providers: [], actions: noRowActions, onEdit() {} }
const plan = [{ id: '1', text: 'Survey docs', status: 'active' }]
const lost = { failure: { message: 'no' } }
const refuse = () => chatStore.setState({ refused: { 'chat-1': lost } })

beforeEach(resetChatStore)

describe('TopTray', () => {
  it('renders nothing when no section has anything to say', () => {
    const { container } = render(<TopTray plan={undefined} {...rest} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('holds the plan, queued messages and a failed send in one tray', () => {
    render(<TopTray plan={plan} {...rest} />)
    act(() => {
      refuse()
      seedFeed('chat-1', [ledger().queue('r1', 'later')])
    })
    const tray = screen.getByTestId('agent-top-tray')
    expect(tray).toHaveTextContent('Your message was not sent')
    expect(tray).toHaveTextContent('0 of 1 done')
    expect(tray).toHaveTextContent('later')
    expect(document.querySelectorAll('[data-testid="agent-top-tray"]')).toHaveLength(1)
  })

  it.each([
    { name: 'one', texts: ['one'], said: 'Queued' },
    { name: 'three', texts: ['one', 'two', 'three'], said: '3 queued' },
  ])('shows $name queued again after the thread was closed', ({ texts, said }) => {
    const rows = () => {
      const l = ledger()
      return [l.start('turn-0'), ...texts.map((text) => l.queue(`id-${text}`, text))]
    }
    seedFeed('chat-1', rows())
    const view = render(<TopTray plan={undefined} {...rest} />)
    view.unmount()
    act(() => dropFeed('chat-1'))
    seedFeed('chat-1', rows())

    render(<TopTray plan={undefined} {...rest} />)

    expect(screen.getByText(said)).toBeInTheDocument()
    for (const text of texts) expect(screen.getByText(text)).toBeInTheDocument()
  })

  it('says why a queue waits, and nothing once it goes on', () => {
    const l = ledger()
    seedFeed('chat-1', [l.queue('r1', 'later'), l.hold('daemon_restart')])
    render(<TopTray plan={undefined} {...rest} />)
    expect(screen.getByTestId('agent-queue-held')).toBeInTheDocument()

    act(() => seedFeed('chat-1', [l.release(), l.prompt('r1', 'later')]))

    expect(screen.queryByTestId('agent-top-tray')).toBeNull()
  })

  it('says that a queue waits for its thread to leave the terminal', () => {
    writeChat({ id: 'chat-1', surface: 'terminal' })
    seedFeed('chat-1', [ledger().queue('r1', 'later')])
    render(<TopTray plan={undefined} {...rest} />)
    expect(screen.getByTestId('agent-failed-hint')).toHaveTextContent(/open in the terminal/)
    expect(screen.getByRole('button', { name: 'Send' })).toBeEnabled()
  })

  it('offers what nobody answered for, but not while the queue shows it', () => {
    const send = {
      requestId: 'r1',
      wsId: 'ws',
      text: 'lost on the way',
      takeBack: { id: 't1', isKept: true },
    }
    act(() => showUnanswered('chat-1', send))
    render(<TopTray plan={undefined} {...rest} />)
    expect(screen.getByTestId('agent-unanswered-tray')).toHaveTextContent('lost on the way')

    act(() => seedFeed('chat-1', [ledger().queue('r1', 'lost on the way')]))

    expect(screen.queryByTestId('agent-unanswered-tray')).toBeNull()
    expect(screen.getByTestId('agent-queued-tray')).toBeInTheDocument()
  })

  it.each([
    { name: 'shows a failed send alone', failed: true, offline: false, said: /not sent/ },
    {
      name: 'warns that the host is offline, even with nothing else to say',
      failed: false,
      offline: true,
      said: /offline/i,
    },
  ])('$name', ({ failed, offline, said }) => {
    if (failed) refuse()
    render(<TopTray plan={undefined} offline={offline} {...rest} />)
    expect(screen.getByTestId('agent-top-tray')).toHaveTextContent(said)
  })
})
