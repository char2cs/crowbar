import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { noRowActions } from '@/__tests__/__fixtures__/transcript/row-actions'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/layout/row-virtualizer'
import { TranscriptRows } from '@/features/agent/transcript/transcript-rows'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

function draw(noticesOf: (rows: string[]) => Map<string, SlotNotice[]>) {
  const l = ledger()
  seedFeed('chat-1', [
    l.prompt('r1', 'look'),
    l.start('turn-1', 'r1'),
    l.text('turn-1', 'm1', 0, 'Done.', true),
    l.end('turn-1'),
  ])
  const rows = [...chatStore.getState().feeds['chat-1']!.order]
  const virtualizer = {
    getTotalSize: () => 200,
    getVirtualItems: () => rows.map((_, index) => ({ index, start: index * 100 })),
    measureElement: () => {},
  } as unknown as RowVirtualizer
  const onAction = vi.fn()
  const model = {
    rows,
    itemOf: (id: string) => chatStore.getState().feeds['chat-1']?.items.get(id),
    places: new Map([[rows[0]!, { firstTurn: true }]]),
    groups: new Map(),
    parts: new Map(),
  }
  render(
    <TranscriptRows
      chatId="chat-1"
      model={model}
      virtualizer={virtualizer}
      providers={[]}
      actions={noRowActions}
      handover={{ id: undefined, settle: vi.fn() }}
      notices={{ byRow: noticesOf(rows), onAction }}
    />,
  )
  return { rows, onAction }
}

describe('TranscriptRows', () => {
  it('draws each virtual row at its offset with the first turn divider', () => {
    draw(() => new Map())
    expect(screen.getByText('look')).toBeInTheDocument()
    expect(screen.getByText('Done.')).toBeInTheDocument()
    expect(document.querySelector('[data-index="1"]')).toHaveStyle({
      transform: 'translateY(100px)',
    })
  })

  it('draws the notices of a row under it', () => {
    const notice: SlotNotice = { extensionId: 'git', text: 'Becoming a branch', tone: 'muted' }
    const { rows } = draw((ids) => new Map([[ids[1]!, [notice]]]))
    expect(rows).toHaveLength(2)
    expect(screen.getByTestId('agent-thread-notice')).toHaveTextContent('Becoming a branch')
  })
})
