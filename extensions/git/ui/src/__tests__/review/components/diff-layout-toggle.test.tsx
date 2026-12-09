import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { DiffLayoutToggle } from '@/review/components/diff-layout-toggle'

describe('DiffLayoutToggle', () => {
  it.each([
    { value: 'split', pressed: 'Side-by-side diff', other: 'Inline diff' },
    { value: 'unified', pressed: 'Inline diff', other: 'Side-by-side diff' },
  ] as const)('marks only the $value layout as pressed', ({ value, pressed, other }) => {
    render(<DiffLayoutToggle value={value} onChange={vi.fn()} />)

    expect(screen.getByRole('button', { name: pressed }).getAttribute('aria-pressed')).toBe('true')
    expect(screen.getByRole('button', { name: other }).getAttribute('aria-pressed')).toBe('false')
  })

  it.each([
    { name: 'Side-by-side diff', next: 'split' },
    { name: 'Inline diff', next: 'unified' },
  ])('reports $next when "$name" is clicked', ({ name, next }) => {
    const onChange = vi.fn()
    render(<DiffLayoutToggle value="unified" onChange={onChange} />)

    fireEvent.click(screen.getByRole('button', { name }))

    expect(onChange).toHaveBeenCalledWith(next)
  })
})
