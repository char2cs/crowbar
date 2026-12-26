import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useCommitDraft } from '@/changes/commit/use-commit-draft'

describe('useCommitDraft', () => {
  it('commits every uncommitted path until one is left out, and clear starts over', () => {
    const { result } = renderHook(() => useCommitDraft(['a.ts', 'b.ts']))
    expect(result.current.paths).toEqual(['a.ts', 'b.ts'])

    act(() => {
      result.current.setMessage('fix')
      result.current.togglePath('a.ts')
    })
    expect(result.current.message).toBe('fix')
    expect(result.current.paths).toEqual(['b.ts'])

    act(() => result.current.togglePath('a.ts'))
    expect(result.current.paths).toEqual(['a.ts', 'b.ts'])

    act(() => {
      result.current.togglePath('b.ts')
      result.current.clear()
    })
    expect(result.current.message).toBe('')
    expect(result.current.paths).toEqual(['a.ts', 'b.ts'])
  })
})
