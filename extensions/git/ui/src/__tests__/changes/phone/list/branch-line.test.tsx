import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { BranchLine } from '@/changes/phone/list/branch-line'

const FILES = [
  listed('a.ts', { additions: 30, deletions: 2 }),
  listed('b.ts', { additions: 4, deletions: 0 }),
]

const READ = { files: FILES, loaded: true, complete: true, failed: false }

describe('BranchLine', () => {
  it.each([
    ['every file read', 'feature', READ, 'feature+34−2'],
    ['files still to come', 'feature', { ...READ, complete: false }, 'feature'],
    ['nothing changed', 'feature', { ...READ, files: [] }, 'feature'],
    ['nothing read', 'feature', undefined, 'feature'],
    ['no branch', '', READ, ''],
  ])('with %s shows only what is true', (_name, branch, listing, shown) => {
    const { container } = render(<BranchLine branch={branch} listing={listing} />)
    expect(container.textContent).toBe(shown)
  })
})
