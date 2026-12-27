import { useMemo } from 'react'
import type { AnnotationsByPath } from '@/review/annotation/annotations-by-path'
import type { ReviewThread } from '@/review/thread/review-thread'
import { groupAnnotationsByPath, threadToAnnotation } from './thread-annotation'

export function useAnnotationsByPath(
  threads: readonly ReviewThread[],
  draft: ReviewThread | null,
): AnnotationsByPath {
  const threadAnnotations = useMemo(() => groupAnnotationsByPath(threads), [threads])
  return useMemo(() => {
    if (draft == null) return threadAnnotations
    const merged = new Map(threadAnnotations)
    merged.set(draft.filePath, [...(merged.get(draft.filePath) ?? []), threadToAnnotation(draft)])
    return merged
  }, [draft, threadAnnotations])
}
