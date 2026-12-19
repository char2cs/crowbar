import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/transcript/rows/notice-row.test.tsx
import { NoticeRow } from '@/features/agent/transcript/rows/notice/notice-row'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
=======
import { NoticeRow } from '@/features/agent/transcript/rows/notice/notice-row'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/transcript/rows/notice/notice-row.test.tsx

const base: SlotNotice = { extensionId: 'git', text: 'Becoming a branch', tone: 'muted' }

describe('a thread notice row', () => {
  const cases: { name: string; notice: SlotNotice; retry: boolean; turn: string | null }[] = [
    { name: 'a plain notice', notice: base, retry: false, turn: null },
    {
      name: 'a notice under a turn',
      notice: { ...base, turnId: 'u1' },
      retry: false,
      turn: 'u1',
    },
    {
      name: 'a notice with an action',
      notice: { ...base, action: 'git.branch-out-retry', params: { branch: 'heron' } },
      retry: true,
      turn: null,
    },
  ]

  it.each(cases)('draws $name in the marker look', ({ notice, retry, turn }) => {
    const { container } = render(<NoticeRow notice={notice} onAction={vi.fn()} />)
    expect(screen.getByTestId('agent-thread-notice')).toHaveTextContent('Becoming a branch')
    expect(screen.getByRole('separator')).toBeInTheDocument()
    expect(!!screen.queryByRole('button', { name: 'Retry' })).toBe(retry)
    expect(container.querySelector('[data-turn-id]')?.getAttribute('data-turn-id') ?? null).toBe(
      turn,
    )
  })

  it('hands the notice to the action when Retry is pressed', () => {
    const onAction = vi.fn()
    const notice = { ...base, action: 'git.branch-out-retry' }
    render(<NoticeRow notice={notice} onAction={onAction} />)
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(onAction).toHaveBeenCalledWith(notice)
  })
})
