import { describe, expect, it } from 'vitest'
import { isActionChip } from '@/features/tabs/components/chip/is-action-chip'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'

function chip(overrides: Partial<SlotChip>): SlotChip {
  return { extensionId: 'ext', segments: [], ...overrides }
}

describe('isActionChip', () => {
  it.each([
    { name: 'accepts a chip with an action', source: chip({ action: 'run' }), expected: true },
    { name: 'rejects a chip without one', source: chip({}), expected: false },
  ])('$name', ({ source, expected }) => {
    expect(isActionChip(source)).toBe(expected)
  })
})
