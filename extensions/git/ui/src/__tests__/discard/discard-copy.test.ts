import { describe, expect, it } from 'vitest'
import { discardTitle, dropBranchLabel, riskSummary } from '@/discard/discard-copy'
import type { DiscardRisk } from '@/discard/risk/discard-risk'

function risk(uncommittedFiles: number, unmergedCommits: number): DiscardRisk {
  return { label: 'l', branch: 'b', defaultBranch: false, uncommittedFiles, unmergedCommits }
}

describe('riskSummary', () => {
  it.each([
    [2, 1, '2 uncommitted files · 1 unmerged commit'],
    [1, 0, '1 uncommitted file'],
    [0, 3, '3 unmerged commits'],
    [0, 0, ''],
  ])('counts %i files and %i commits as %j', (files, commits, expected) => {
    expect(riskSummary(risk(files, commits))).toBe(expected)
  })
})

describe('discard copy', () => {
  it('titles the confirm with the workspace and names the branch on the box', () => {
    expect(discardTitle('Fix')).toBe('Delete workspace “Fix” and lose work?')
    expect(dropBranchLabel('feat/x')).toBe('Also delete branch feat/x')
  })
})
