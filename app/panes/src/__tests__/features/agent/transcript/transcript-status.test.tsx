import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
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
