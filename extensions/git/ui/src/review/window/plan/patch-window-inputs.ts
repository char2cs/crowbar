import type { DiffScope } from '@/listing/diff-scope'
import type { AnnotationsByPath } from '@/review/annotation/annotations-by-path'
import type { PieceList } from '@/review/piece/piece-list'

export interface PatchWindowInputs {
  scope: DiffScope
  active: boolean
  list: PieceList
  complete: boolean
  annotationsByPath: AnnotationsByPath
}
