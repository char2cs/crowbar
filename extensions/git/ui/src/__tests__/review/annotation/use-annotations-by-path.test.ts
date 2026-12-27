import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useAnnotationsByPath } from '@/review/annotation/use-annotations-by-path'
import type { ReviewThread } from '@/review/thread/review-thread'

function thread(id: string, filePath: string, lineNumber: number): ReviewThread {
  return {
    id,
    filePath,
    lineNumber,
    startLine: lineNumber,
    endLine: lineNumber,
    side: 'new',
    messages: [],
    isResolved: false,
  }
}

const THREADS = [thread('t1', 'a.ts', 4), thread('t2', 'a.ts', 1)]

describe('useAnnotationsByPath', () => {
  it.each([
    { name: 'groups the threads by file in line order', draft: null, shown: ['t2', 't1'] },
    {
      name: 'adds the draft to its file',
      draft: thread('draft', 'a.ts', 9),
      shown: ['t2', 't1', 'draft'],
    },
  ])('$name', ({ draft, shown }) => {
    const { result } = renderHook(() => useAnnotationsByPath(THREADS, draft))
    expect(result.current.get('a.ts')?.map((a) => a.metadata.id)).toEqual(shown)
  })
})
