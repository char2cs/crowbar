import type { ListedFile } from '@/listing/listed-file'
import type { FileMark } from './file-mark'
import type { ViewedMarks } from './viewed-marks'

const KINDS: Record<ListedFile['status'], string> = {
  added: 'A',
  untracked: 'A',
  deleted: 'D',
  renamed: 'R',
  modified: 'M',
}

function signatureOf({ status, oldPath = '', additions, deletions }: ListedFile): string {
  return `${KINDS[status]}|${oldPath}|${additions}|${deletions}`
}

export function markOf(file: ListedFile): FileMark {
  return { path: file.path, signature: signatureOf(file) }
}

export function isViewed(marks: ViewedMarks, file: ListedFile): boolean {
  return marks.get(file.path) === signatureOf(file)
}
