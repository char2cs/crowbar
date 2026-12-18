import type { ReactNode } from 'react'
import { Badge } from '@/review/control/basic/badge'
import type { ReviewView } from './review-view'

interface TabItem {
  value: ReviewView
  label: string
  badge?: ReactNode
}

export function reviewTabItems(
  threadCount: number,
  fileCount: number | undefined,
): readonly TabItem[] {
  const filesBadge = fileCount === undefined ? undefined : <Badge>{fileCount}</Badge>
  return [
    { value: 'conversation', label: 'Conversation', badge: <Badge>{threadCount}</Badge> },
    { value: 'files', label: 'Files changed', badge: filesBadge },
  ]
}
