import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BranchReviewHeader } from '@/review/components/branch-review-header'

describe('BranchReviewHeader', () => {
  it('shows only the title until the stats are known', () => {
    render(<BranchReviewHeader />)

    expect(screen.getByRole('heading', { name: 'Branch review' })).toBeTruthy()
    expect(screen.queryByText(/files?$/)).toBeNull()
  })

  it.each([
    { files: 1, shown: '1 file' },
    { files: 3, shown: '3 files' },
    { files: 0, shown: '0 files' },
  ])('shows $shown with the line totals', ({ files, shown }) => {
    render(<BranchReviewHeader stats={{ files, additions: 12, deletions: 4 }} />)

    expect(screen.getByText(shown)).toBeTruthy()
    expect(screen.getByText('+12')).toBeTruthy()
    expect(screen.getByText('-4')).toBeTruthy()
  })
})
