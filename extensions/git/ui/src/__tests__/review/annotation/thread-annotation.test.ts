import { describe, expect, it } from 'vitest'
import {
  countThreadsByPath,
  groupAnnotationsByPath,
  isGeneralThread,
  threadToAnnotation,
  toAnnotationSide,
  toThreadSide,
} from '@/review/annotation/thread-annotation'
import type { ReviewThread } from '@/review/thread/model/review-thread'

function thread(id: string, filePath: string, lineNumber: number, side: 'old' | 'new' = 'new') {
  return {
    id,
    filePath,
    lineNumber,
    startLine: lineNumber,
    endLine: lineNumber,
    side,
    messages: [],
    isResolved: false,
  } satisfies ReviewThread
}

describe('thread annotations', () => {
  it.each([
    { thread: thread('a', '', 0), general: true },
    { thread: thread('b', 'a.ts', 3), general: false },
  ])('treats thread $thread.id as general: $general', ({ thread: value, general }) => {
    expect(isGeneralThread(value)).toBe(general)
  })

  it.each([
    { side: 'old', annotation: 'deletions' },
    { side: 'new', annotation: 'additions' },
  ] as const)('maps the $side side to $annotation and back', ({ side, annotation }) => {
    expect(toAnnotationSide(side)).toBe(annotation)
    expect(toThreadSide(annotation)).toBe(side)
  })

  it('anchors an annotation on the thread line and side', () => {
    const value = thread('a', 'a.ts', 8, 'old')

    expect(threadToAnnotation(value)).toEqual({
      side: 'deletions',
      lineNumber: 8,
      metadata: value,
    })
  })

  it('groups file threads by path in line order and leaves general threads out', () => {
    const threads = [
      thread('late', 'a.ts', 9),
      thread('general', '', 0),
      thread('early', 'a.ts', 2),
      thread('other', 'b.ts', 1),
    ]

    const grouped = groupAnnotationsByPath(threads)

    expect([...grouped.keys()]).toEqual(['a.ts', 'b.ts'])
    expect(grouped.get('a.ts')?.map((annotation) => annotation.metadata.id)).toEqual([
      'early',
      'late',
    ])
    expect(countThreadsByPath(threads)).toEqual({ 'a.ts': 2, 'b.ts': 1 })
  })
})
