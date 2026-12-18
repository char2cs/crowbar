import type { CodeViewItem, CodeViewLineSelection } from '@pierre/diffs'
import type { ReactNode } from 'react'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { ReviewAnnotation } from './review-annotation'

interface HoveredLineReader {
  (): unknown
}

export interface ReviewAnnotationLayer {
  annotationsByPath: ReadonlyMap<string, ReviewAnnotation[]>
  threadCounts: Readonly<Record<string, number>>
  threadsFor(path: string): ReviewThread[]
  onSelectedLinesChange(selection: CodeViewLineSelection | null): void
  renderAnnotation(annotation: ReviewAnnotation): ReactNode
  renderGutterUtility(
    getHoveredLine: HoveredLineReader,
    item: CodeViewItem<ReviewThread>,
  ): ReactNode
}
