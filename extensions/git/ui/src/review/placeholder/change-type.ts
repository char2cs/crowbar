import type { ChangeTypes } from '@pierre/diffs'
import type { ListedFile } from '@/listing/listed-file'
import type { ReviewPiece } from '@/review/piece/review-piece'

const TYPES: Record<ListedFile['status'], ChangeTypes> = {
  added: 'new',
  untracked: 'new',
  deleted: 'deleted',
  renamed: 'rename-changed',
  modified: 'change',
}

const TWO_SIDED: readonly ChangeTypes[] = ['change', 'rename-changed']

const TWO_SIDED_WITHOUT_EXPANSION: ChangeTypes = 'rename-pure'

export function changeTypeOf({ file, part }: ReviewPiece): ChangeTypes {
  const type = TYPES[file.status]
  return part && TWO_SIDED.includes(type) ? TWO_SIDED_WITHOUT_EXPANSION : type
}
