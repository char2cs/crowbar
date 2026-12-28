import type { ReviewAnnotation } from './review-annotation'

export type AnnotationsByPath = ReadonlyMap<string, readonly ReviewAnnotation[]>
