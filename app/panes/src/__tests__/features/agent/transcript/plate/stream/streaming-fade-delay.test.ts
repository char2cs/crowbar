import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TText } from 'platejs'
import { createPlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import {
  CHAT_FRESH_BORN_MARK,
  CHAT_FRESH_DELAY_MARK,
  CHAT_FRESH_MARK,
  applyStreamedValue,
  freshDecorations,
} from '@/features/agent/transcript/plate/stream/streaming-value-patch'
import { resumedFadeDelay } from '@/features/agent/transcript/plate/stream/streaming-fade-delay'

const freshEditor = () => createPlateEditor({ plugins: chatComposerPlugins })
const editor = freshEditor()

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
    expect(resumedFadeDelay(editor, leaf(marks))).toBe(expected)
  })

  it('counts down the wait of a run it has already painted, to the end of the fade', () => {
    const now = vi.spyOn(performance, 'now')
    const born = leaf({
      [CHAT_FRESH_MARK]: 1,
      [CHAT_FRESH_DELAY_MARK]: 100,
      [CHAT_FRESH_BORN_MARK]: 42,
    })
    now.mockReturnValue(1_000)
    expect(resumedFadeDelay(editor, born)).toBe(100)
    now.mockReturnValue(1_064)
    expect(resumedFadeDelay(editor, born)).toBe(100 - 64)
    now.mockReturnValue(60_000)
    expect(resumedFadeDelay(editor, born)).toBe(-260)
  })
})

describe('resumedFadeDelay: a remount resumes the fade rather than restarting it', () => {
  const animatedRangesFor = (markdown: string) => {
    const editor = createPlateEditor({
      plugins: chatComposerPlugins,
      value: chatMarkdownToValue(''),
    })
    applyStreamedValue(editor, chatMarkdownToValue(markdown))
    const entry = [...editor.api.nodes({ at: [] })].find(
      ([node]) => typeof (node as { text?: string }).text === 'string',
    )
    if (!entry) throw new Error('no text leaf found')
    const ranges = freshDecorations(editor, entry) as unknown as Record<string, unknown>[]
    return { editor, animated: ranges.filter((r) => r.chatFresh !== undefined) }
  }

  it('hands a span mounting mid-fade the remainder of its own wait', () => {
    const now = vi.spyOn(performance, 'now')
    now.mockReturnValue(1_000)
    const { editor, animated } = animatedRangesFor('one two three four')
    expect(animated.length).toBeGreaterThan(1)

    const atBirth = animated.map((r) => resumedFadeDelay(editor, r as never) as number)
    now.mockReturnValue(1_208)
    const remounted = animated.map((r) => resumedFadeDelay(editor, r as never) as number)

    remounted.forEach((delay, i) => {
      expect(delay).toBeCloseTo(Math.max(atBirth[i]! - 208, -260), 5)
    })
  })

  it('mounts a run older than its whole window already finished, never blank', () => {
    const now = vi.spyOn(performance, 'now')
    now.mockReturnValue(1_000)
    const { editor, animated } = animatedRangesFor('one two three four')

    for (const range of animated) resumedFadeDelay(editor, range as never)

    now.mockReturnValue(1_000 + 736)
    for (const range of animated) {
      expect(resumedFadeDelay(editor, range as never)).toBe(-260)
    }
  })

  it('never asks for a delay that outlives the fade, however old the run is', () => {
    const now = vi.spyOn(performance, 'now')
    now.mockReturnValue(1_000)
    const { editor, animated } = animatedRangesFor('one two three four')
    now.mockReturnValue(1_000 + 60_000)
    for (const range of animated) {
      expect(resumedFadeDelay(editor, range as never)).toBeGreaterThanOrEqual(-260)
    }
  })
})
