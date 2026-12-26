import { describe, expect, it } from 'vitest'
import {
  CASCADE_LEAD,
  REMOVE_AT_RISK_TITLE,
  REMOVE_TITLE,
  repoSubject,
} from '@/removerepo/remove-repo-copy'

describe('remove repo copy', () => {
  it('keeps the repository name out of the titles and says it in the body', () => {
    expect([REMOVE_TITLE, REMOVE_AT_RISK_TITLE, repoSubject('billing')]).toEqual([
      'Delete repository?',
      'Delete repository and lose work?',
      'Repository “billing”',
    ])
  })

  it('never says folder in the cascade lead', () => {
    expect(CASCADE_LEAD.join(' ').toLowerCase()).not.toContain('folder')
  })
})
