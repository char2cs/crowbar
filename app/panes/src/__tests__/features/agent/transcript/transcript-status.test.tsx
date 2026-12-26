import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { drawTranscript as draw } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { chatStore } from '@/features/agent/stores/chat-store'
import { failFeed, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { TranscriptStatus } from '@/features/agent/transcript/transcript-status'

describe('TranscriptStatus', () => {
  it.each([
    { name: 'loading while the feed connects', status: 'connecting', text: 'Loading messages…' },
    { name: 'the refusal when the feed errors', status: 'error', text: 'no access' },
  ] as const)('shows $name', ({ status, text }) => {
    render(<TranscriptStatus status={status} empty refusal="no access" onOpenTerminal={vi.fn()} />)
    expect(screen.getByText(text, { exact: false })).toBeInTheDocument()
  })

  it('offers the terminal and a default message when the feed errors without a reason', () => {
    const open = vi.fn()
    render(<TranscriptStatus status="error" empty refusal={undefined} onOpenTerminal={open} />)
    expect(screen.getByText(/Crowbar keeps trying/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Terminal' }))
    expect(open).toHaveBeenCalled()
  })

  it.each([
    { name: 'rows exist', status: 'error', empty: false },
    { name: 'the feed is live', status: 'live', empty: true },
  ] as const)('shows nothing when $name', ({ status, empty }) => {
    const { container } = render(
      <TranscriptStatus status={status} empty={empty} refusal="x" onOpenTerminal={vi.fn()} />,
    )
    expect(container).toBeEmptyDOMElement()
  })
})

beforeEach(() => chatStore.setState({ feeds: {}, outbox: {} }))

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
