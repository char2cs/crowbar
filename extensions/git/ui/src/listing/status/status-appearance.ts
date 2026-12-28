import type { ListedFile } from '../listed-file'
import type { StatusTone } from './status-tone'

type ChangedStatus = ListedFile['status']

const TONES: Record<ChangedStatus, StatusTone> = {
  added: 'positive',
  untracked: 'positive',
  modified: 'warning',
  deleted: 'negative',
  renamed: 'accent',
}

const LETTERS: Record<ChangedStatus, string> = {
  added: 'A',
  untracked: 'A',
  modified: 'M',
  deleted: 'D',
  renamed: 'R',
}

export function statusTone(status: ChangedStatus): StatusTone {
  return TONES[status]
}

export function statusLetter(status: ChangedStatus): string {
  return LETTERS[status]
}
