import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import { ReasoningRow } from '@/features/agent/transcript/rows/message/reasoning-row'

const item = (startedAt: string, endedAt: string): ReasoningItem => ({
  kind: 'reasoning',
  id: 'r:turn-1:m1',
  seq: 4,
  turnId: 'turn-1',
  at: endedAt,
  text: 'Checking **the schema** first',
  startedAt,
  endedAt,
})

beforeEach(resetChatStore)

describe('ReasoningRow', () => {
  it('collapses reasoning to Thought for Ns, and stays open when drawn again', () => {
    const thought = item('2026-10-01T12:00:00Z', '2026-10-01T12:00:12Z')
    const drawn = render(<ReasoningRow chatId="c1" item={thought} />)
    const toggle = screen.getByRole('button', { name: 'Thought for 12s' })
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText(/Checking/)).toBeNull()
    fireEvent.click(toggle)
    expect(screen.getByText(/Checking/)).toBeInTheDocument()
    drawn.unmount()
    render(<ReasoningRow chatId="c1" item={thought} />)
    expect(screen.getByText(/Checking/)).toBeInTheDocument()
  })

  it.each([
    ['12 seconds apart', '2026-10-01T12:00:12Z', 'Thought for 12s'],
    ['the same instant', '2026-10-01T12:00:00Z', 'Thought'],
  ])('names the row by its time when it ran %s', (_, endedAt, name) => {
    render(<ReasoningRow chatId="c1" item={item('2026-10-01T12:00:00Z', endedAt)} />)
    expect(screen.getByRole('button', { name })).toBeInTheDocument()
  })

  it('says a cut text is a preview once opened, and offers the whole of it', () => {
    const cut = { ...item('2026-10-01T12:00:00Z', '2026-10-01T12:00:12Z'), fullSeq: 4 }
    render(<ReasoningRow chatId="c1" item={cut} />)
    expect(screen.queryByText(/Preview only/)).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Thought for 12s' }))
    expect(screen.getByRole('button', { name: 'Show full text' })).toBeInTheDocument()
  })
})
