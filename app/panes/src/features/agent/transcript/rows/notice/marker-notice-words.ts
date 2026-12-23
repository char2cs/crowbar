import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { NoticeActions } from '@/features/agent/transcript/lib/notice/notice-actions'
import { warningHeadline } from '@/features/agent/transcript/lib/failure/turn-failure'

interface NoticeWords {
  text: string
  rest?: string
}

interface NoticeAction {
  label: string
  onClick: () => void
}

const SESSION_CONFLICT: NoticeWords = {
  text: 'This session moved to another chat.',
  rest: 'Its terminal here was closed so nothing goes unrecorded.',
}

function legacyWords(detail: string | undefined): NoticeWords {
  const count = /^(\d+) legacy record/.exec(detail ?? '')?.[1]
  if (!count) return { text: detail || 'Some older records could not be converted.' }
  return {
    text: `${count} older ${count === '1' ? 'record' : 'records'} could not be converted.`,
    rest: 'They were written before the last upgrade.',
  }
}

export function noticeWords(item: MarkerItem): NoticeWords | undefined {
  if (item.marker === 'warning') return warningHeadline(item.detail)
  if (item.marker === 'session_conflict') return SESSION_CONFLICT
  if (item.marker === 'legacy_unreadable') return legacyWords(item.detail)
  return undefined
}

export const isNotice = (item: TranscriptItem | undefined) =>
  item?.kind === 'marker' && noticeWords(item) !== undefined

export function noticeAction(item: MarkerItem, actions: NoticeActions): NoticeAction | undefined {
  if (item.marker === 'warning' && /\b(context|compact)/i.test(item.detail ?? '')) {
    return actions.compact && { label: 'Compact now', onClick: actions.compact }
  }
  const other = item.chat
  if (item.marker === 'session_conflict' && other) {
    return { label: 'Open that chat', onClick: () => actions.openChat(other) }
  }
  return undefined
}
