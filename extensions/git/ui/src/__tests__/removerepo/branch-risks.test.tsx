import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BranchRisks } from '@/removerepo/branch-risks'

describe('BranchRisks', () => {
  it('lists every branch with its own counts', () => {
    render(
      <BranchRisks
        branches={[
          { branch: 'feat/a', risk: { uncommittedFiles: 2, unmergedCommits: 1 } },
          { branch: 'feat/b', risk: { uncommittedFiles: 0, unmergedCommits: 1 } },
        ]}
      />,
    )

    expect(screen.getAllByRole('listitem').map((item) => item.textContent)).toEqual([
      'feat/a2 uncommitted files · 1 unmerged commit',
      'feat/b1 unmerged commit',
    ])
  })
})
