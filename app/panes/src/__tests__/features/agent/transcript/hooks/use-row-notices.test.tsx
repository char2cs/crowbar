import { renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { useRowNotices } from '@/features/agent/transcript/hooks/use-row-notices'
import { ThreadNoticesProvider } from '@/features/agent/transcript/rows/thread-notices-provider'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

const notice: SlotNotice = { extensionId: 'git', text: 'Becoming a branch', tone: 'muted' }
const notices = [notice]
const client = {
  threadNotices: () => notices,
  onThreadNotices: () => () => {},
  slotAction: vi.fn(),
}
const wrapper = ({ children }: { children: ReactNode }) => (
  <ThreadNoticesProvider client={client}>{children}</ThreadNoticesProvider>
)

describe('useRowNotices', () => {
  it('places the notices of the thread on the rows and hands out their action', () => {
    const itemOf = () => ({ turnId: 't1' }) as TranscriptItem
    const { result } = renderHook(() => useRowNotices({ rows: ['a'], itemOf }), { wrapper })
    expect(result.current.byRow.get('a')).toEqual([notice])
    result.current.onAction({ ...notice, action: 'git.retry' })
    expect(client.slotAction).toHaveBeenCalledWith('git', 'git.retry', undefined)
  })
})
