import type { FolderMark } from '@/changes/tree/model/folder-mark'
import type { ViewedMarks } from './viewed-marks'

export function withoutMarks(current: ViewedMarks, marks: readonly FolderMark[]): ViewedMarks {
  const touched = new Set(marks.map((mark) => mark.path))
  return Object.fromEntries(Object.entries(current).filter(([path]) => !touched.has(path)))
}

export function withMarks(current: ViewedMarks, marks: readonly FolderMark[]): ViewedMarks {
  const added = marks.map((mark): [string, string] => [mark.path, mark.signature])
  return { ...withoutMarks(current, marks), ...Object.fromEntries(added) }
}
