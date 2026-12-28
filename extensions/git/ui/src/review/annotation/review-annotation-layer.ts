import type { CodeViewItem, CodeViewLineSelection } from '@pierre/diffs'
import type { ReactNode } from 'react'
import type { AnnotationsByPath } from '@/review/annotation/annotations-by-path'
import type { ReviewThread } from '@/review/thread/review-thread'
import type { ReviewAnnotation } from './review-annotation'

interface HoveredLineReader {
  (): unknown
}

export interface ReviewAnnotationLayer {
  annotationsByPath: AnnotationsByPath
  onSelectedLinesChange(selection: CodeViewLineSelection | null): void
  renderAnnotation(annotation: ReviewAnnotation): ReactNode
  renderGutterUtility(
    getHoveredLine: HoveredLineReader,
    item: CodeViewItem<ReviewThread>,
  ): ReactNode
}
