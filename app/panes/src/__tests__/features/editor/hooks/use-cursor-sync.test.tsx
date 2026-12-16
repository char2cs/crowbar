import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { useCursorSync } from '@/features/editor/hooks/use-cursor-sync'
import { useEditorStateStore } from '@/features/editor/stores/state-store'

vi.mock('@/features/editor/monaco/editor-conversions', () => ({
  toEditorPosition: (_model: unknown, position: { lineNumber: number }) => ({
    line: position.lineNumber,
  }),
  toEditorRange: () => undefined,
}))

const setCursorAndSelection = vi.fn()

function managerWith(editor: unknown) {
  return { getRawEditor: () => editor } as unknown as EditorHost['manager']
}

const caretAt = (lineNumber: number) => ({
  getModel: () => ({}),
  getPosition: () => ({ lineNumber, column: 1 }),
  getSelection: () => null,
})

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['requestAnimationFrame', 'cancelAnimationFrame'] })
  setCursorAndSelection.mockClear()
  useEditorStateStore.setState({ actions: { setCursorAndSelection } } as never)
})

afterEach(() => vi.useRealTimers())

describe('useCursorSync', () => {
  it('publishes the caret once per frame however often it is scheduled', () => {
    const { result } = renderHook(() => useCursorSync(managerWith(caretAt(3)), 'p1'))

    act(() => {
      result.current.schedule()
      result.current.schedule()
      vi.advanceTimersToNextFrame()
    })

    expect(setCursorAndSelection).toHaveBeenCalledTimes(1)
    expect(setCursorAndSelection).toHaveBeenCalledWith({ line: 3 }, undefined)
  })

  it('publishes a scheduled caret immediately on flush', () => {
    const { result } = renderHook(() => useCursorSync(managerWith(caretAt(5)), 'p1'))

    act(() => {
      result.current.schedule()
      result.current.flush()
    })

    expect(setCursorAndSelection).toHaveBeenCalledWith({ line: 5 }, undefined)
  })

  it.each([
    ['no editor', null],
    ['no model', { getModel: () => null, getPosition: () => ({}), getSelection: () => null }],
    ['no caret', { getModel: () => ({}), getPosition: () => null, getSelection: () => null }],
  ] as [string, unknown][])('publishes nothing with %s', (_name, editor) => {
    const { result } = renderHook(() => useCursorSync(managerWith(editor), 'p1'))

    act(() => {
      result.current.schedule()
      result.current.flush()
    })

    expect(setCursorAndSelection).not.toHaveBeenCalled()
  })

  it('drops a scheduled publish on unmount', () => {
    const { result, unmount } = renderHook(() => useCursorSync(managerWith(caretAt(1)), 'p1'))

    act(() => result.current.schedule())
    unmount()
    vi.advanceTimersToNextFrame()

    expect(setCursorAndSelection).not.toHaveBeenCalled()
  })
})
