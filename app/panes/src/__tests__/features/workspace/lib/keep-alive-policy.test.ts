import { describe, it, expect } from 'vitest'
import { planRetention } from '@/features/workspace/lib/keep-alive-policy'

const viewed = Array.from({ length: 12 }, (_, i) => ({ wsId: `v${i}`, hasViewChat: true }))

describe('planRetention', () => {
  it.each([
    [
      'a lone active workspace with no view chat',
      [{ wsId: 'a', hasViewChat: false }],
      'a',
      ['a'],
      [],
    ],
    ['no entries', [], 'a', [], []],
    [
      'a non-active workspace that has a view chat',
      [
        { wsId: 'active', hasViewChat: false },
        { wsId: 'viewed', hasViewChat: true },
      ],
      'active',
      ['active', 'viewed'],
      [],
    ],
    [
      'a non-active workspace the instant it has no view chat',
      [
        { wsId: 'active', hasViewChat: false },
        { wsId: 'stale', hasViewChat: false },
      ],
      'active',
      ['active'],
      ['stale'],
    ],
    [
      'an active workspace absent from the entries',
      [{ wsId: 'other', hasViewChat: false }],
      'active',
      [],
      ['other'],
    ],
    [
      'only entries with a view chat when nothing is active (home route)',
      [
        { wsId: 'a', hasViewChat: true },
        { wsId: 'b', hasViewChat: false },
      ],
      null,
      ['a'],
      ['b'],
    ],
    [
      'every workspace with a view chat, however many there are',
      [{ wsId: 'active', hasViewChat: false }, ...viewed],
      'active',
      ['active', ...viewed.map((v) => v.wsId)],
      [],
    ],
    [
      'input order in both lists',
      [
        { wsId: 'x', hasViewChat: false },
        { wsId: 'y', hasViewChat: false },
        { wsId: 'z', hasViewChat: true },
      ],
      'y',
      ['y', 'z'],
      ['x'],
    ],
  ])('keeps %s', (_name, entries, active, retain, evict) => {
    expect(planRetention(entries, active)).toEqual({ retain, evict })
  })
})
