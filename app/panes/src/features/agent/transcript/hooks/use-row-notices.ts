import { useMemo } from 'react'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { noticesByRow } from '@/features/agent/transcript/lib/notice/notices-by-row'
import { useThreadNotices } from '@/features/agent/transcript/rows/thread-notices-provider'

interface NoticeModel {
  rows: string[]
  itemOf: (id: string) => TranscriptItem | undefined
}

export function useRowNotices({ rows, itemOf }: NoticeModel) {
  const thread = useThreadNotices()
  const byRow = useMemo(
    () => noticesByRow({ notices: thread.notices, rows, itemOf }),
    [thread.notices, rows, itemOf],
  )
  return { byRow, onAction: thread.onAction }
}
