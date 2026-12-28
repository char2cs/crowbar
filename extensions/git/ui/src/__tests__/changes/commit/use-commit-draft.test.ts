import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useCommitDraft } from '@/changes/commit/use-commit-draft'

describe('useCommitDraft', () => {
  it('leaves nothing out until a file is unticked, and clear starts over', () => {
    const { result } = renderHook(() => useCommitDraft())
    const skipped = () => [...result.current.skipped]
    expect(skipped()).toEqual([])

    act(() => {
      result.current.setMessage('fix')
      result.current.togglePath('a.ts')
    })
    expect(result.current.message).toBe('fix')
    expect(skipped()).toEqual(['a.ts'])

    act(() => result.current.togglePath('a.ts'))
    expect(skipped()).toEqual([])

    act(() => {
      result.current.togglePath('b.ts')
      result.current.clear()
    })
    expect(result.current.message).toBe('')
    expect(skipped()).toEqual([])
  })
})
