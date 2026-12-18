import type { DragSubjectBase } from '../hit/drag-subject-base'

export interface DropZone<S extends DragSubjectBase, Hit> {
  attr: string
  hit(subjects: readonly S[], el: Element, point: { x: number; y: number }): Hit | null
}
