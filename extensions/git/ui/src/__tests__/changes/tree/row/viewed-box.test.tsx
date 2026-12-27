import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ViewedBox } from '@/changes/tree/row/viewed-box'

describe('ViewedBox', () => {
  it.each([
    { name: 'an unviewed file', viewed: 0, total: 1, checked: false, mixed: false },
    { name: 'a viewed file', viewed: 1, total: 1, checked: true, mixed: false },
    { name: 'a folder partly viewed', viewed: 1, total: 2, checked: false, mixed: true },
    { name: 'a folder all viewed', viewed: 2, total: 2, checked: true, mixed: false },
  ])('draws $name and toggles on a click', ({ viewed, total, checked, mixed }) => {
    const onToggle = vi.fn()
    render(<ViewedBox path="src" viewed={viewed} total={total} onToggle={onToggle} />)
    const box = screen.getByRole<HTMLInputElement>('checkbox', { name: 'Viewed src' })
    expect(box.checked).toBe(checked)
    expect(box.indeterminate).toBe(mixed)

    fireEvent.click(box)

    expect(onToggle).toHaveBeenCalledTimes(1)
  })
})
