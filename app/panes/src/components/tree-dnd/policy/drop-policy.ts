import type { AllowedModes } from './allowed-modes'
import type { DragSubjectBase } from '../hit/drag-subject-base'
import type { DropTargetBase } from './drop-target-base'

export interface DropPolicy<
  S extends DragSubjectBase = DragSubjectBase,
  T extends DropTargetBase = DropTargetBase,
> {
  allowedModes(subjects: readonly S[], target: T): AllowedModes
  edgeBandFor(kind: string): number
}
