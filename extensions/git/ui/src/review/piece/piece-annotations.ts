import type { AnnotationsByPath } from '@/review/annotation/annotations-by-path'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'
import type { PieceList } from './piece-list'
import type { ReviewPiece } from './review-piece'

export function annotationsOf(
  piece: ReviewPiece,
  list: PieceList,
  annotationsByPath: AnnotationsByPath,
): ReviewAnnotation[] {
  const { path } = piece.file
  const inFile = annotationsByPath.get(path) ?? []
  return inFile.filter(({ metadata: { lineNumber, side } }) => {
    const holder = list.at({ path, line: { number: lineNumber, side } })
    return holder?.id === piece.id
  })
}
