import type { CodeViewItem, FileDiffMetadata } from '@pierre/diffs'
import { useMemo } from 'react'
import { signatureOf } from '@/review/window/patch/review-placeholder'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'

export function useReviewItems(
  placeholders: ReadonlyMap<string, FileDiffMetadata>,
  annotationsByPath: ReadonlyMap<string, ReviewAnnotation[]>,
  viewedPaths: ReadonlySet<string>,
) {
  const items = useMemo<CodeViewItem<ReviewThread>[]>(
    () =>
      [...placeholders].map(([path, fileDiff]) => ({
        id: path,
        type: 'diff',
        fileDiff,
        annotations: annotationsByPath.get(path),
        collapsed: viewedPaths.has(path),
        version: 0,
      })),
    [annotationsByPath, placeholders, viewedPaths],
  )
  const paths = useMemo(() => items.map((item) => item.id), [items])
  const signature = useMemo(() => signatureOf(paths), [paths])
  const lineCounts = useMemo(
    () =>
      Object.fromEntries(
        [...placeholders].map(([path, fileDiff]) => [path, fileDiff.unifiedLineCount]),
      ),
    [placeholders],
  )
  return { items, paths, signature, lineCounts }
}
