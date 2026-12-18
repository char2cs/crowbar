import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SearchHitList } from '@/review/search/bar/search-hit-list'
import type { SearchHit } from '@/review/search/model/search-hit'

const HITS: SearchHit[] = [
  { path: 'a.ts', side: 'new', lineNumber: 3, preview: 'const a = 1' },
  { path: 'b.ts', side: 'old', lineNumber: 9, preview: 'const b = 2' },
]

describe('SearchHitList', () => {
  it('renders nothing without hits', () => {
    const { container } = render(<SearchHitList hits={[]} activeIndex={-1} onSelect={vi.fn()} />)

    expect(container.textContent).toBe('')
  })

  it('lists the hits, marks the active one and reports the chosen index', () => {
    const onSelect = vi.fn()
    render(<SearchHitList hits={HITS} activeIndex={1} onSelect={onSelect} />)

    fireEvent.click(screen.getByRole('button', { name: /a\.ts/ }))

    expect(onSelect).toHaveBeenCalledWith(0)
    expect(screen.getByRole('button', { name: /b\.ts/ }).getAttribute('aria-current')).toBe('true')
    expect(screen.getByRole('button', { name: /a\.ts/ }).getAttribute('aria-current')).toBeNull()
  })
})
