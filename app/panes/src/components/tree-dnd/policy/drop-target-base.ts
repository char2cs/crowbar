import type { DragSubjectBase } from '../hit/drag-subject-base'

export interface DropTargetBase extends DragSubjectBase {
  expanded?: boolean
  hasChildren?: boolean
}
