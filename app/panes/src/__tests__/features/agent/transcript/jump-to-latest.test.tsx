import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { JumpToLatest } from '@/features/agent/transcript/jump-to-latest'

describe('JumpToLatest', () => {
  it('is an arrow-only button that still names itself', () => {
    const onJump = vi.fn()
    render(<JumpToLatest onJump={onJump} />)
    const button = screen.getByRole('button', { name: 'Jump to latest' })
    expect(button.textContent).toBe('')
    fireEvent.click(button)
    expect(onJump).toHaveBeenCalledOnce()
  })
})
