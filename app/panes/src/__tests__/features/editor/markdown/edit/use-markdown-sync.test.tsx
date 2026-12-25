import { act, renderHook } from '@testing-library/react'
import type { Value } from 'platejs'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { parseMarkdown } from '@/features/editor/markdown/source/markdown-serialization'
import { useMarkdownSync } from '@/features/editor/markdown/edit/use-markdown-sync'

const SINK_DELAY_MS = 150

function setup(content: string) {
  const write = vi.fn()
  const stop = vi.fn()
  const holdPending = vi.fn(() => stop)
  const view = renderHook(
    (current: string) => useMarkdownSync({ content: current, write, holdPending }),
    { initialProps: content },
  )
  return { write, stop, holdPending, ...view }
}

const type = (children: Value, result: { current: ReturnType<typeof useMarkdownSync> }) => {
  result.current.editor.children = children
  act(() => result.current.onChange())
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('useMarkdownSync', () => {
  it('writes an edit once the editor has been quiet', () => {
    const { write, result } = setup('# Hello\n')

    type(parseMarkdown('# Changed\n').value, result)
    expect(write).not.toHaveBeenCalled()
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))

    expect(write).toHaveBeenCalledTimes(1)
    expect(write.mock.calls[0]?.[0]).toContain('Changed')
  })

  it('does not write when the serialized text matches the baseline', () => {
    const { write, result } = setup('# Hello\n')

    type(result.current.editor.children as Value, result)
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))

    expect(write).not.toHaveBeenCalled()
  })

  it.each([
    ['with frontmatter', '---\ntitle: T\n---\n\n# Reloaded\n', 'title: T'],
    ['without frontmatter', '# Reloaded\n', ''],
  ])('adopts new content %s while pristine without writing it back', (_name, next, frontmatter) => {
    const { write, result, rerender } = setup('# Hello\n')

    rerender(next)

    expect(result.current.frontmatterText).toContain(frontmatter)
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))
    expect(write).not.toHaveBeenCalled()
  })

  it('flushes a pending edit and releases the hold on unmount', () => {
    const { write, stop, result, unmount } = setup('# Hello\n')

    type(parseMarkdown('# Changed\n').value, result)
    unmount()

    expect(stop).toHaveBeenCalledTimes(1)
    expect(write.mock.calls.at(-1)?.[0]).toContain('Changed')
  })
})

describe('useMarkdownSync revisions', () => {
  function numbered() {
    const write = vi.fn()
    const holdPending = () => () => {}
    const view = renderHook(
      ({ content, revision }: { content: string; revision: number }) =>
        useMarkdownSync({ content, revision, write, holdPending }),
      { initialProps: { content: '# Hello\n', revision: 0 } },
    )
    return { write, ...view }
  }

  it('names the older revision when an unsent edit made it refuse the newer text', () => {
    const { write, result, rerender } = numbered()

    type(parseMarkdown('# Typed\n').value, result)
    rerender({ content: '# From disk\n', revision: 1 })
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))

    expect(write.mock.calls[0]).toEqual([expect.stringContaining('Typed'), 0])
  })

  it('names the newer revision once it has adopted that text', () => {
    const { write, result, rerender } = numbered()

    rerender({ content: '# From disk\n', revision: 1 })
    type(parseMarkdown('# Typed\n').value, result)
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))

    expect(write.mock.calls[0]).toEqual([expect.stringContaining('Typed'), 1])
  })

  it('names the newer revision once its own text comes back under it', () => {
    const { write, result, rerender } = numbered()

    type(parseMarkdown('# Typed\n').value, result)
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))
    rerender({ content: write.mock.calls[0]?.[0], revision: 3 })
    type(parseMarkdown('# Typed on\n').value, result)
    act(() => vi.advanceTimersByTime(SINK_DELAY_MS))

    expect(write.mock.calls[1]).toEqual([expect.stringContaining('Typed on'), 3])
  })
})
