import type { ChangedStatus } from '../types/changed-status'
import type { StatusTone } from '../types/status-tone'

const TONES: Record<ChangedStatus, StatusTone> = {
  added: 'positive',
  untracked: 'positive',
  modified: 'warning',
  'staged-modified': 'warning',
  deleted: 'negative',
  conflicted: 'negative',
  renamed: 'accent',
}

const LETTERS: Record<ChangedStatus, string> = {
  added: 'A',
  untracked: 'U',
  modified: 'M',
  'staged-modified': 'M',
  conflicted: 'M',
  deleted: 'D',
  renamed: 'R',
}

export function statusTone(status: ChangedStatus): StatusTone {
  return TONES[status]
}

export function statusLetter(status: ChangedStatus): string {
  return LETTERS[status]
}
