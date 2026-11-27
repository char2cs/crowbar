import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/ledger-rows'
import { chatStore, openFeed } from '@/features/agent/stores/chat-store'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work-group-row'

const UNTIL = '2026-10-01T12:00:06.000Z'

beforeEach(() => {
  chatStore.setState({ feeds: {} })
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

  it('says 1 step for a group of one', () => {
    render(<WorkGroupRow chatId="chat-1" id="g:t:a" members={['t:a']} until={UNTIL} />)
    expect(screen.getByRole('button', { name: /1 step$/ })).toBeInTheDocument()
  })
})
