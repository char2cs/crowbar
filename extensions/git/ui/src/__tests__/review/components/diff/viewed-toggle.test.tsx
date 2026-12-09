import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ViewedToggle } from '@/review/components/diff/viewed-toggle'

describe('ViewedToggle', () => {
  it.each([
    { viewed: false, next: true },
    { viewed: true, next: false },
  ])('reports viewed=$next when toggled from viewed=$viewed', ({ viewed, next }) => {
    const onToggle = vi.fn()
    render(<ViewedToggle path="a.ts" viewed={viewed} onToggle={onToggle} />)

    fireEvent.click(screen.getByRole('checkbox', { name: 'Viewed' }))

    expect(onToggle).toHaveBeenCalledWith({ path: 'a.ts', viewed: next })
  })
})
