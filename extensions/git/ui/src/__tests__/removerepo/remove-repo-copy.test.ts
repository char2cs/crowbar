import { describe, expect, it } from 'vitest'
import { CASCADE_LEAD, removeAtRiskTitle, removeTitle } from '@/removerepo/remove-repo-copy'

describe('remove repo copy', () => {
  it.each([
    ['the confirm', removeTitle, 'Delete repository “billing”?'],
    ['the at-risk step', removeAtRiskTitle, 'Delete repository “billing” and lose work?'],
  ])('titles %s with the repository label', (_name, title, expected) => {
    expect(title('billing')).toBe(expected)
  })

  it('never says folder in the cascade lead', () => {
    expect(CASCADE_LEAD.join(' ').toLowerCase()).not.toContain('folder')
  })
})
