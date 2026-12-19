import { describe, expect, it } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/transcript/lib/notices-by-row.test.ts
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { noticesByRow } from '@/features/agent/transcript/lib/notice/notices-by-row'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
=======
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { noticesByRow } from '@/features/agent/transcript/lib/notice/notices-by-row'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/transcript/lib/notice/notices-by-row.test.ts

const items: Record<string, Partial<TranscriptItem>> = {
  a: { turnId: 't1' },
  b: { turnId: 't1' },
  c: { turnId: 't2' },
}
const itemOf = (id: string) => items[id] as TranscriptItem | undefined
const notice = (turnId?: string): SlotNotice => ({
  extensionId: 'git',
  text: 'n',
  tone: 'muted',
  ...(turnId && { turnId }),
})

describe('noticesByRow', () => {
  it.each([
    { name: 'the last row of the turn it names', turnId: 't1', row: 'b' },
    { name: 'the last row when it names no turn', turnId: undefined, row: 'c' },
    { name: 'the last row when its turn is gone', turnId: 'gone', row: 'c' },
  ])('places a notice on $name', ({ turnId, row }) => {
    const placed = noticesByRow({ notices: [notice(turnId)], rows: ['a', 'b', 'c'], itemOf })
    expect([...placed.keys()]).toEqual([row])
  })

  it('keeps notices of one row in order and places none without rows', () => {
    const first = notice('t2')
    const second = { ...notice('t2'), text: 'm' }
    const placed = noticesByRow({ notices: [first, second], rows: ['a', 'c'], itemOf })
    expect(placed.get('c')).toEqual([first, second])
    expect(noticesByRow({ notices: [first], rows: [], itemOf }).size).toBe(0)
  })
})
