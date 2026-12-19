<<<<<<< HEAD:app/panes/src/features/agent/transcript/lib/notices-by-row.ts
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
=======
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/lib/notice/notices-by-row.ts

interface NoticeQuery {
  notices: SlotNotice[]
  rows: string[]
  itemOf: (id: string) => TranscriptItem | undefined
}

function lastRowOfTurns({ rows, itemOf }: NoticeQuery): Map<string, string> {
  const lastRowOf = new Map<string, string>()
  for (const id of rows) {
    const turnId = itemOf(id)?.turnId
    if (turnId) lastRowOf.set(turnId, id)
  }
  return lastRowOf
}

export function noticesByRow(query: NoticeQuery): Map<string, SlotNotice[]> {
  const lastRowOf = lastRowOfTurns(query)
  const placed = new Map<string, SlotNotice[]>()
  for (const notice of query.notices) {
    const row = (notice.turnId && lastRowOf.get(notice.turnId)) || query.rows.at(-1)
    if (row) placed.set(row, [...(placed.get(row) ?? []), notice])
  }
  return placed
}
