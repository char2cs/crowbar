import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BranchPill } from '@/changes/panel/branch-pill'

describe('BranchPill', () => {
  it.each([
    ['feature', 'main', 'feature→main'],
    ['feature', null, 'feature'],
    ['feature', '', 'feature'],
  ])('%s with parent %s reads %j', (branch, parent, text) => {
    const { container } = render(<BranchPill branch={branch} parent={parent} />)
    expect(container.textContent).toBe(text)
  })
})
