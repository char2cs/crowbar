import { describe, expect, it } from 'vitest'
import { statusLetter, statusTone } from '@/changes/tree/status/status-appearance'
import type { ChangedStatus } from '@/changes/tree/status/changed-status'

const CASES: [ChangedStatus, string, string][] = [
  ['modified', 'M', 'warning'],
  ['staged-modified', 'M', 'warning'],
  ['added', 'A', 'positive'],
  ['untracked', 'U', 'positive'],
  ['deleted', 'D', 'negative'],
  ['conflicted', 'M', 'negative'],
  ['renamed', 'R', 'accent'],
]

describe('status appearance', () => {
  it.each(CASES)('%s is drawn as %s in the %s tone', (status, letter, tone) => {
    expect(statusLetter(status)).toBe(letter)
    expect(statusTone(status)).toBe(tone)
  })
})
