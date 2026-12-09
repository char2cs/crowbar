import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileThreadCount } from '@/review/components/diff/file-thread-count'

describe('FileThreadCount', () => {
  it.each([0, -1])('shows nothing for %s threads', (count) => {
    const { container } = render(<FileThreadCount path="a.ts" count={count} onReveal={vi.fn()} />)

    expect(container.textContent).toBe('')
  })

  it.each([
    { count: 1, label: '1 comment' },
    { count: 4, label: '4 comments' },
  ])('labels $count threads "$label" and reveals the file threads', ({ count, label }) => {
    const onReveal = vi.fn()
    render(<FileThreadCount path="a.ts" count={count} onReveal={onReveal} />)

    fireEvent.click(screen.getByRole('button', { name: label }))

    expect(onReveal).toHaveBeenCalledWith('a.ts')
  })
})
