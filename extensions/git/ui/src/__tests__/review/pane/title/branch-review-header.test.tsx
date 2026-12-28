import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BranchReviewHeader } from '@/review/pane/title/branch-review-header'

const SUBJECT = { title: 'Fix the tax', branch: 'feature/tax', parent: 'main' }

describe('BranchReviewHeader', () => {
  it.each([
    { subject: SUBJECT, title: 'Fix the tax' },
    { subject: { ...SUBJECT, title: '' }, title: 'feature/tax' },
    { subject: { title: '', branch: '', parent: null }, title: 'Branch review' },
  ])('is titled $title', ({ subject, title }) => {
    render(<BranchReviewHeader subject={subject} />)

    expect(screen.getByRole('heading', { name: title })).toBeTruthy()
    expect(screen.queryByText(/files?$/)).toBeNull()
  })

  it.each([
    { parent: 'main', shown: ['feature/tax', 'main'] },
    { parent: null, shown: ['feature/tax'] },
    { parent: '', shown: ['feature/tax'] },
  ])('names the branch and its parent $parent', ({ parent, shown }) => {
    render(<BranchReviewHeader subject={{ ...SUBJECT, parent }} />)

    const names = [...document.querySelectorAll('[title]')].map((name) => name.textContent)
    expect(names).toEqual(shown)
  })

  it.each([
    { files: '1', shown: '1 file' },
    { files: '3', shown: '3 files' },
    { files: '0', shown: '0 files' },
    { files: '5000+', shown: '5000+ files' },
  ])('shows $shown with the line totals', ({ files, shown }) => {
    const stats = { files, lines: { additions: 12, deletions: 4 } }
    render(<BranchReviewHeader subject={SUBJECT} stats={stats} />)

    expect(screen.getByText(shown)).toBeTruthy()
    expect(screen.getByText('+12')).toBeTruthy()
    expect(screen.getByText('-4')).toBeTruthy()
  })

  it('leaves the line totals out until they are known', () => {
    const { container } = render(<BranchReviewHeader subject={SUBJECT} stats={{ files: '9+' }} />)
    expect(container.textContent).not.toMatch(/[+-]\d/)
  })
})
