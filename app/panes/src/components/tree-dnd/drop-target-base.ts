import type { DragSubjectBase } from './drag-subject-base'

export interface DropTargetBase extends DragSubjectBase {
  expanded?: boolean
  hasChildren?: boolean
}
