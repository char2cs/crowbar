import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useAnnotationGroups } from '@/review/annotation/use-annotation-groups'
import type { ReviewThread } from '@/review/thread/model/review-thread'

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

describe('useAnnotationGroups', () => {
  it('groups annotations per file, counts them and looks up the threads of a file', () => {
    const { result } = renderHook(() => useAnnotationGroups(THREADS, null))

    expect(result.current.annotationsByPath.get('a.ts')?.map((a) => a.lineNumber)).toEqual([1, 4])
    expect(result.current.threadCounts).toEqual({ 'a.ts': 2 })
    expect(result.current.threadsFor('a.ts').map((t) => t.id)).toEqual(['t2', 't1'])
    expect(result.current.threadsFor('b.ts')).toEqual([])
  })

  it('adds the draft to the annotations of its file but not to the counts', () => {
    const draft = thread('draft', 'a.ts', 9)

    const { result } = renderHook(() => useAnnotationGroups(THREADS, draft))

    expect(result.current.annotationsByPath.get('a.ts')?.map((a) => a.metadata.id)).toEqual([
      't2',
      't1',
      'draft',
    ])
    expect(result.current.threadCounts).toEqual({ 'a.ts': 2 })
    expect(result.current.threadsFor('a.ts')).toHaveLength(2)
  })
})
