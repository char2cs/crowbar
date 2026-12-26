import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { PlanSnapshotItem } from '@/features/agent/stores/item/dialogue/plan-snapshot-item'
import { PlanRow } from '@/features/agent/transcript/rows/message/plan-row'

const plan = (steps: PlanSnapshotItem['items']): PlanSnapshotItem =>
  ({
    kind: 'plan',
    id: 'plan:1',
    seq: 1,
    at: '',
    turnId: 'turn-1',
    items: steps,
  }) as PlanSnapshotItem

describe('PlanRow', () => {
  it('counts the finished steps and keeps the list closed until asked', () => {
    render(
      <PlanRow
        item={plan([
          { id: 'a', text: 'Write it', status: 'done' },
          { id: 'b', text: 'Ship it', status: 'pending' },
        ])}
      />,
    )
    const toggle = screen.getByRole('button', { name: /Tasks · 1\/2 done/ })
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText('Write it')).toBeNull()
    fireEvent.click(toggle)
    expect(screen.getByText('Write it')).toHaveAttribute('data-status', 'done')
    expect(screen.getByText('Ship it')).toHaveAttribute('data-status', 'pending')
  })

  it('lists steps that carry no id, even when two say the same thing', () => {
    render(
      <PlanRow
        item={plan([
          { text: 'Again', status: 'pending' },
          { text: 'Again', status: 'pending' },
        ])}
      />,
    )
    fireEvent.click(screen.getByRole('button'))
    expect(screen.getAllByText('Again')).toHaveLength(2)
  })
})
