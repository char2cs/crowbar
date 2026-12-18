import type { ChangeRow } from '@/changes/tree/model/change-row'
import type { FolderMark } from '@/changes/tree/model/folder-mark'

interface ViewedPose {
  checked: boolean
  mixed: boolean
}

export function rowMarks(row: ChangeRow): FolderMark[] {
  if (row.kind === 'folder') return row.marks
  return [{ path: row.file.path, signature: row.file.signature }]
}

export function viewedPose(row: ChangeRow): ViewedPose {
  if (row.kind === 'file') return { checked: row.viewed, mixed: false }
  const all = row.marks.length > 0 && row.viewed === row.marks.length
  return { checked: all, mixed: row.viewed > 0 && !all }
}

export function rowPath(row: ChangeRow): string {
  return row.kind === 'file' ? row.file.path : row.path
}
