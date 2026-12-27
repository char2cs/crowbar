import { describe, expect, it } from 'vitest'
import { statusLetter, statusTone } from '@/listing/status/status-appearance'

describe('status appearance', () => {
  it.each([
    ['modified', 'M', 'warning'],
    ['added', 'A', 'positive'],
    ['untracked', 'A', 'positive'],
    ['deleted', 'D', 'negative'],
    ['renamed', 'R', 'accent'],
  ] as const)('%s is drawn as %s in the %s tone', (status, letter, tone) => {
    expect(statusLetter(status)).toBe(letter)
    expect(statusTone(status)).toBe(tone)
  })
})
