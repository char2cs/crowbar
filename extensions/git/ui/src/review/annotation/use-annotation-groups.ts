import { useCallback, useMemo } from 'react'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import { countThreadsByPath, groupAnnotationsByPath, threadToAnnotation } from './thread-annotation'

export function useAnnotationGroups(threads: readonly ReviewThread[], draft: ReviewThread | null) {
  const threadAnnotations = useMemo(() => groupAnnotationsByPath(threads), [threads])
  const threadCounts = useMemo(() => countThreadsByPath(threads), [threads])
  const annotationsByPath = useMemo(() => {
    if (draft == null) return threadAnnotations
    const merged = new Map(threadAnnotations)
    merged.set(draft.filePath, [...(merged.get(draft.filePath) ?? []), threadToAnnotation(draft)])
    return merged
  }, [draft, threadAnnotations])
  const threadsFor = useCallback(
    (path: string) => threadAnnotations.get(path)?.map((annotation) => annotation.metadata) ?? [],
    [threadAnnotations],
  )
  return { threadCounts, annotationsByPath, threadsFor }
}
