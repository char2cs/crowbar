import { describe, it, expect } from 'vitest'
import { shouldScrollScrollback } from '@/features/terminal/lib/xterm/wheel-routing'

describe('shouldScrollScrollback', () => {
  it.each([
    ['a plain wheel for a tracking app on the primary buffer', false, 'any', 'normal', false],
    ['Shift+wheel on the primary buffer', true, 'any', 'normal', true],
    ['a plain wheel without mouse tracking', false, 'none', 'normal', false],
    ['a plain wheel with tracking unknown', false, undefined, 'normal', false],
    ['Shift+wheel on the alternate buffer', true, 'any', 'alternate', false],
    ['a plain wheel on the alternate buffer', false, 'any', 'alternate', false],
  ] as const)('for %s the answer is %s', (_case, shiftKey, tracking, buffer, expected) => {
    expect(shouldScrollScrollback({ shiftKey }, tracking, buffer)).toBe(expected)
  })
})
