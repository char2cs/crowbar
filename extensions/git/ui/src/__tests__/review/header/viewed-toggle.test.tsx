import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ViewedToggle } from '@/review/header/viewed-toggle'

describe('ViewedToggle', () => {
  it.each([true, false])('shows viewed=%s and toggles on a click', (viewed) => {
    const onToggle = vi.fn()
    render(<ViewedToggle viewed={viewed} onToggle={onToggle} />)

    const box = screen.getByRole<HTMLInputElement>('checkbox', { name: 'Viewed' })
    expect(box.checked).toBe(viewed)

    fireEvent.click(box)

    expect(onToggle).toHaveBeenCalledTimes(1)
  })
})
