import type { FileMark } from '@/viewed/file-mark'
import { markOf } from '@/viewed/file-signature'
import type { ChangedFolder } from './changed-folder'

export function marksUnder(folder: ChangedFolder): FileMark[] {
  return [...folder.files.map(({ file }) => markOf(file)), ...folder.folders.flatMap(marksUnder)]
}
