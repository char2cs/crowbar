import type { FileDiffMetadata } from '@pierre/diffs'
import type { DiffScope } from '@/review/file/diff-scope'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'

export interface PatchWindowInputs {
  scope: DiffScope
  active: boolean
  placeholders: ReadonlyMap<string, FileDiffMetadata>
  paths: readonly string[]
  lineCounts: Readonly<Record<string, number>>
  viewedPaths: ReadonlySet<string>
  annotationsByPath: ReadonlyMap<string, ReviewAnnotation[]>
}
