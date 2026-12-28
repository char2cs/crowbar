import type { ReviewChanged } from '@/frame/review-changed'
import type { FileMark } from './file-mark'
import type { ViewedMarks } from './viewed-marks'

export interface ViewedChange {
  marks: readonly FileMark[]
  viewed: boolean
}

export function changesOf({ marked = {}, cleared = [] }: ReviewChanged): ViewedChange[] {
  const marks = Object.entries(marked).map(([path, signature]) => ({ path, signature }))
  const gone = cleared.map((path) => ({ path, signature: '' }))
  return [
    { marks, viewed: true },
    { marks: gone, viewed: false },
  ]
}

export function withChange(current: ViewedMarks, { marks, viewed }: ViewedChange): ViewedMarks {
  const next = new Map(current)
  const mark = ({ path, signature }: FileMark) => next.set(path, signature)
  const clear = ({ path }: FileMark) => next.delete(path)
  marks.forEach(viewed ? mark : clear)
  return next
}
