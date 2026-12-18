import type { AnnotationSide } from '@pierre/diffs'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { ReviewAnnotation } from './review-annotation'

export function isGeneralThread(thread: ReviewThread): boolean {
  return thread.filePath === ''
}

export function toAnnotationSide(side: ReviewThread['side']): AnnotationSide {
  return side === 'old' ? 'deletions' : 'additions'
}

export function toThreadSide(side: AnnotationSide): ReviewThread['side'] {
  return side === 'deletions' ? 'old' : 'new'
}

export function threadToAnnotation(thread: ReviewThread): ReviewAnnotation {
  return { side: toAnnotationSide(thread.side), lineNumber: thread.lineNumber, metadata: thread }
}

function groupByPath(threads: readonly ReviewThread[]): Map<string, ReviewThread[]> {
  const fileThreads = threads.filter((thread) => !isGeneralThread(thread))
  return fileThreads.reduce(
    (groups, thread) =>
      groups.set(thread.filePath, [...(groups.get(thread.filePath) ?? []), thread]),
    new Map<string, ReviewThread[]>(),
  )
}

export function groupAnnotationsByPath(
  threads: readonly ReviewThread[],
): Map<string, ReviewAnnotation[]> {
  return new Map(
    [...groupByPath(threads)].map(([path, list]) => [
      path,
      [...list].sort((a, b) => a.lineNumber - b.lineNumber).map(threadToAnnotation),
    ]),
  )
}

export function countThreadsByPath(threads: readonly ReviewThread[]): Record<string, number> {
  return Object.fromEntries([...groupByPath(threads)].map(([path, list]) => [path, list.length]))
}
