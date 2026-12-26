import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import { openFeed } from '@/features/agent/stores/feed/feed-folds'
import { WorkMembers } from '@/features/agent/transcript/rows/work/work-members'

beforeEach(() => {
  chatStore.setState({ feeds: {} })
  openFeed('chat-1')
})

describe('WorkMembers', () => {
  it('draws each call and thought as its own row, in order', () => {
    const l = ledger()
    seedFeed('chat-1', [
      l.start('turn-1'),
      l.tool('turn-1', 'a', 'post'),
      l.row('reasoning', { messageId: 'm1', text: 'Check the schema' }, { turnId: 'turn-1' }),
      l.tool('turn-1', 'b', 'post'),
    ])
    const members = ['t:a', 'r:turn-1:m1', 't:b']
    const { container } = render(<WorkMembers chatId="chat-1" members={members} />)
    expect(
      [...container.querySelectorAll('[data-row-id]')].map((row) =>
        row.getAttribute('data-row-id'),
      ),
    ).toEqual(members)
    expect(screen.getByRole('button', { name: /^Thought/ })).toBeInTheDocument()
  })
})
