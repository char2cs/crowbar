import { describe, expect, it } from 'vitest'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { compact, placesOf, samePlace } from '@/features/agent/transcript/lib/layout/row-places'

const user = (id: string, origin = 'crowbar') => ({ id, kind: 'user', origin })
const text = (id: string) => ({ id, kind: 'text' })
const tool = (id: string) => ({ id, kind: 'tool' })
const marker = (id: string, name = 'compaction_ended') => ({ id, kind: 'marker', marker: name })

function places(rows: object[], options: { working?: boolean; fromStart?: boolean } = {}) {
  const byId = new Map(rows.map((row) => [(row as { id: string }).id, row as TranscriptItem]))
  return placesOf({
    ids: rows.map((row) => (row as { id: string }).id),
    itemOf: (id) => byId.get(id),
    working: options.working ?? false,
    fromStart: options.fromStart ?? true,
  })
}

describe('placesOf', () => {
  it('marks the first turn, the first reply and the closing bar of a finished run', () => {
    const drawn = places([user('u1'), text('t1'), text('t2')])
    expect(drawn.get('u1')).toEqual({ firstTurn: true })
    expect(drawn.get('t1')).toEqual({ firstReply: true, turnbar: false })
    expect(drawn.get('t2')).toEqual({ firstReply: false, turnbar: true })
  })

  it.each([
    { name: 'a run still being worked on', options: { working: true }, bar: false },
    { name: 'a tool interrupting the run', options: { working: false }, bar: false, tool: true },
    { name: 'a marker inside the run', options: { working: false }, bar: true, marker: true },
  ])('closes $name', ({ options, bar, ...between }) => {
    const rows = [user('u1'), text('t1')]
    if ('tool' in between) rows.push(tool('x'))
    if ('marker' in between) rows.push(marker('m'))
    expect(places(rows, options).get('t1')?.turnbar).toBe(bar)
  })

  it('does not name a first turn for a transcript that does not start at the beginning', () => {
    expect(places([user('u1')], { fromStart: false }).get('u1')).toEqual({ firstTurn: false })
  })

  it('skips harness and note prompts', () => {
    const drawn = places([user('u1', 'harness'), user('u2', 'note')])
    expect(drawn.size).toBe(0)
  })
})

describe('samePlace', () => {
  it.each([
    { a: undefined, b: { firstTurn: true }, same: false },
    { a: { firstTurn: true }, b: { firstTurn: true }, same: true },
    { a: { turnbar: true }, b: { turnbar: false }, same: false },
  ])('compares $a with $b', ({ a, b, same }) => {
    expect(samePlace(a, b)).toBe(same)
  })
})

describe('compact', () => {
  it.each([
    { id: 'g:1', item: undefined, tight: true },
    { id: 'a', item: tool('a'), tight: true },
    { id: 'a', item: marker('a'), tight: true },
    { id: 'a', item: marker('a', 'warning'), tight: false },
    { id: 'a', item: text('a'), tight: false },
  ])('answers $tight for $id', ({ id, item, tight }) => {
    expect(compact(id, item as TranscriptItem | undefined)).toBe(tight)
  })
})
