import type { CodeViewItem, FileDiffMetadata } from '@pierre/diffs'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'
import { isSamePlaceholder } from '@/review/placeholder/placeholder-diff'
import type { ReviewThread } from '@/review/thread/review-thread'

export type PieceItem = CodeViewItem<ReviewThread>

interface PieceContent {
  id: string
  fileDiff: FileDiffMetadata
  annotations: ReviewAnnotation[]
  collapsed: boolean
}

function isSameAnnotation(shown: ReviewAnnotation, next: ReviewAnnotation | undefined): boolean {
  const samePlace = shown.side === next?.side && shown.lineNumber === next.lineNumber
  return samePlace && shown.metadata === next?.metadata
}

function hasAnnotations(shown: readonly ReviewAnnotation[], next: readonly ReviewAnnotation[]) {
  const same = shown.every((annotation, at) => isSameAnnotation(annotation, next[at]))
  return same && shown.length === next.length
}

export function showsDiff(item: PieceItem | undefined, fileDiff: FileDiffMetadata): boolean {
  if (item?.type !== 'diff') return false
  return item.fileDiff === fileDiff || isSamePlaceholder(item.fileDiff, fileDiff)
}

function showsAll(item: PieceItem, { annotations, collapsed }: PieceContent): boolean {
  const shown = (item.annotations ?? []) as ReviewAnnotation[]
  return item.collapsed === collapsed && hasAnnotations(shown, annotations)
}

export function pieceItem(
  shown: PieceItem | undefined,
  content: PieceContent,
  version: number,
): PieceItem {
  const same = shown !== undefined && showsDiff(shown, content.fileDiff)
  if (same && showsAll(shown, content)) return shown
  return { ...content, type: 'diff', version }
}
