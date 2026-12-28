import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { isDraftThread, useThreadDraft } from '@/review/thread/composer/use-thread-draft'

function setup(posted = true) {
  const postThread = vi.fn().mockResolvedValue(posted)
  const clearError = vi.fn()
  const hook = renderHook(() => useThreadDraft(postThread, clearError))
  return { postThread, clearError, hook }
}

describe('useThreadDraft', () => {
  it.each([
    { range: { start: 5, end: 9, side: 'additions' }, line: 9, start: 5, side: 'new' },
    { range: { start: 9, end: 5, side: 'deletions' }, line: 9, start: 5, side: 'old' },
    {
      range: { start: 7, end: 3, side: 'additions', endSide: 'deletions' },
      line: 7,
      start: 7,
      side: 'new',
    },
  ] as const)('drafts $range on line $line from $start', ({ range, line, start, side }) => {
    const { hook, clearError } = setup()

    act(() => hook.result.current.startDraft('a.ts', range))

    const draft = hook.result.current.draft
    expect(clearError).toHaveBeenCalledTimes(1)
    expect(draft && isDraftThread(draft)).toBe(true)
    expect(draft).toMatchObject({ filePath: 'a.ts', lineNumber: line, startLine: start, side })
  })

  it('follows the line selection of the viewer and drops the draft when it is cleared', () => {
    const { hook } = setup()

    act(() =>
      hook.result.current.onSelectedLinesChange({
        id: 'b.ts\u00003',
        range: { start: 2, end: 2, side: 'additions' },
      } as never),
    )
    expect(hook.result.current.draft?.filePath).toBe('b.ts')

    act(() => hook.result.current.onSelectedLinesChange(null))
    expect(hook.result.current.draft).toBeNull()
  })

  it.each([
    { posted: true, remaining: false },
    { posted: false, remaining: true },
  ])(
    'posts the draft and keeps it only when posting failed ($posted)',
    async ({ posted, remaining }) => {
      const { hook, postThread } = setup(posted)
      act(() => hook.result.current.startDraft('a.ts', { start: 4, end: 4, side: 'additions' }))

      await act(() => hook.result.current.submitDraft('please fix'))

      expect(postThread).toHaveBeenCalledWith({
        filePath: 'a.ts',
        line: 4,
        startLine: 4,
        endLine: 4,
        side: 'new',
        body: 'please fix',
      })
      expect(hook.result.current.draft !== null).toBe(remaining)
    },
  )

  it('posts nothing without a draft and can cancel one', async () => {
    const { hook, postThread } = setup()

    await act(() => hook.result.current.submitDraft('x'))
    act(() => hook.result.current.startDraft('a.ts', { start: 1, end: 1, side: 'additions' }))
    act(() => hook.result.current.cancelDraft())

    expect(postThread).not.toHaveBeenCalled()
    expect(hook.result.current.draft).toBeNull()
  })
})
