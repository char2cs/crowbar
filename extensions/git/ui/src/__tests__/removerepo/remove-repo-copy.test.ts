import { describe, expect, it } from 'vitest'
import { CASCADE_LEAD, removeAtRiskTitle, removeTitle } from '@/removerepo/remove-repo-copy'

describe('remove repo copy', () => {
  it('titles the confirm with the repository label', () => {
    expect(removeTitle('billing')).toBe('Delete repository “billing”?')
  })

  it('titles the at-risk step with the repository label', () => {
    expect(removeAtRiskTitle('billing')).toBe('Delete repository “billing” and lose work?')
  })

  it('never says folder in the cascade lead', () => {
    expect(CASCADE_LEAD.join(' ').toLowerCase()).not.toContain('folder')
  })
})
