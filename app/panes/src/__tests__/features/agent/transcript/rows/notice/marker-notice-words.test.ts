import { describe, expect, it, vi } from 'vitest'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import {
  isNotice,
  noticeAction,
  noticeWords,
} from '@/features/agent/transcript/rows/notice/marker-notice-words'

const marker = (parts: Partial<MarkerItem>): MarkerItem =>
  ({ kind: 'marker', id: 'm', seq: 1, at: '', marker: 'warning', ...parts }) as MarkerItem

describe('noticeWords', () => {
  it.each([
    {
      name: 'a conflicting session',
      item: { marker: 'session_conflict' },
      text: 'This session moved to another chat.',
    },
    {
      name: 'one unreadable legacy record',
      item: { marker: 'legacy_unreadable', detail: '1 legacy record' },
      text: '1 older record could not be converted.',
    },
    {
      name: 'several unreadable legacy records',
      item: { marker: 'legacy_unreadable', detail: '3 legacy records' },
      text: '3 older records could not be converted.',
    },
    {
      name: 'unreadable records without a count',
      item: { marker: 'legacy_unreadable' },
      text: 'Some older records could not be converted.',
    },
  ])('says $name', ({ item, text }) => {
    expect(noticeWords(marker(item as Partial<MarkerItem>))?.text).toBe(text)
  })

  it('says nothing for a marker drawn as a divider', () => {
    expect(noticeWords(marker({ marker: 'compaction_ended' }))).toBeUndefined()
  })
})

describe('isNotice', () => {
  it.each([
    { name: 'a conflicting session', item: marker({ marker: 'session_conflict' }), notice: true },
    { name: 'a divider', item: marker({ marker: 'compaction_ended' }), notice: false },
    { name: 'a missing item', item: undefined, notice: false },
  ])('answers $notice for $name', ({ item, notice }) => {
    expect(isNotice(item)).toBe(notice)
  })
})

describe('noticeAction', () => {
  const actions = { compact: vi.fn(), openChat: vi.fn() } as never

  it('offers Compact now on a context warning when compacting is on offer', () => {
    const item = marker({ marker: 'warning', detail: 'context is nearly full' })
    expect(noticeAction(item, actions)?.label).toBe('Compact now')
    expect(noticeAction(item, { openChat: vi.fn() } as never)).toBeUndefined()
  })

  it('opens the chat that holds a conflicting session', () => {
    const openChat = vi.fn()
    const item = marker({ marker: 'session_conflict', chat: 'c2' })
    noticeAction(item, { openChat } as never)?.onClick()
    expect(openChat).toHaveBeenCalledWith('c2')
  })

  it('offers nothing otherwise', () => {
    expect(noticeAction(marker({ marker: 'session_conflict' }), actions)).toBeUndefined()
  })
})
