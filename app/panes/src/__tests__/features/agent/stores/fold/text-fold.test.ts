import { describe, expect, it } from 'vitest'
import { applyRow, emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

describe('text fold', () => {
  it('folds numbered chunks into one text and settles on the final chunk', () => {
    const l = ledger()
    let feed = applyRows(emptyFeed(), [
      l.text('turn-1', 'm1', 1, 'lo'),
      l.text('turn-1', 'm1', 0, 'Hel'),
    ])
    let item = feed.items.get('m:turn-1:m1') as TextItem
    expect(item).toMatchObject({ text: 'Hello', settled: false })
    feed = applyRow(feed, l.text('turn-1', 'm1', 2, '!', true))
    item = feed.items.get('m:turn-1:m1') as TextItem
    expect(item).toMatchObject({ text: 'Hello!', settled: true })
  })

  it('prefers the complete row over chunks once it lands', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.text('turn-1', 'm1', 0, 'Hel'),
      l.text('turn-1', 'm1', 2, 'xx'),
      l.text('turn-1', 'm1', -1, 'Hello world'),
    ])
    expect(feed.items.get('m:turn-1:m1')).toMatchObject({ text: 'Hello world', settled: true })
  })

  it('shows a message that joins its turn reply as that reply', () => {
    const l = ledger()
    const feed = applyRows(emptyFeed(), [
      l.text('turn-1', 'final-turn-1', -1, 'Hello'),
      l.row(
        'assistant_text',
        { messageId: 'm2', index: -1, text: 'Hello there', reply: 'final-turn-1' },
        { turnId: 'turn-1' },
      ),
    ])
    expect(feed.order).toEqual(['m:turn-1:final-turn-1'])
    expect(feed.items.get('m:turn-1:final-turn-1')).toMatchObject({ text: 'Hello there' })
  })

  it('shows a joining message once, though its naming chunk came before its first', () => {
    const l = ledger()
    const joins = { messageId: 'm2', index: 1, final: true, text: ' there', reply: 'final-turn-1' }
    const feed = applyRows(emptyFeed(), [
      l.text('turn-1', 'final-turn-1', -1, 'Hello there'),
      l.end('turn-1'),
      l.row('assistant_text', joins, { turnId: 'turn-1' }),
      l.text('turn-1', 'm2', 0, 'Hello'),
    ])
    expect(feed.order.filter((id) => id.startsWith('m:'))).toEqual(['m:turn-1:final-turn-1'])
  })
})
