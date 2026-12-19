import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TText } from 'platejs'
import {
  CHAT_FRESH_BORN_MARK,
  CHAT_FRESH_DELAY_MARK,
  CHAT_FRESH_MARK,
} from '@/features/agent/transcript/plate/stream/streaming-value-patch'
import { resumedFadeDelay } from '@/features/agent/transcript/plate/stream/streaming-fade-delay'

const leaf = (marks: Record<string, unknown>) => ({ text: 'x', ...marks }) as unknown as TText

afterEach(() => vi.restoreAllMocks())

describe('resumedFadeDelay', () => {
  it.each([
    ['a leaf that is not fading', {}, null],
    [
      'a fading leaf with no birth time as its own delay',
      { [CHAT_FRESH_MARK]: 1, [CHAT_FRESH_DELAY_MARK]: 90 },
      90,
    ],
    [
      'a fading leaf with no delay as no wait',
      { [CHAT_FRESH_MARK]: 1, [CHAT_FRESH_BORN_MARK]: 7 },
      0,
    ],
  ])('reads %s', (_, marks, expected) => {
    expect(resumedFadeDelay(leaf(marks))).toBe(expected)
  })

  it('counts down the wait of a run it has already painted, to the end of the fade', () => {
    const now = vi.spyOn(performance, 'now')
    const born = leaf({
      [CHAT_FRESH_MARK]: 1,
      [CHAT_FRESH_DELAY_MARK]: 100,
      [CHAT_FRESH_BORN_MARK]: 42,
    })
    now.mockReturnValue(1_000)
    expect(resumedFadeDelay(born)).toBe(100)
    now.mockReturnValue(1_064)
    expect(resumedFadeDelay(born)).toBe(100 - 64)
    now.mockReturnValue(60_000)
    expect(resumedFadeDelay(born)).toBe(-260)
  })
})
