import { render, screen } from '@testing-library/react'
import type { PlateElementProps } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { TodoMarkerStatic } from '@/components/ui/todo-marker-static'

const task = ({ checked }: { checked: boolean }) =>
  ({ element: { type: 'p', checked, children: [] } }) as unknown as PlateElementProps

describe('TodoMarkerStatic', () => {
  it.each([true, false])('shows a task checked %s without an editor', (checked) => {
    render(<TodoMarkerStatic {...task({ checked })} />)

    expect(screen.getByRole('checkbox').getAttribute('aria-checked')).toBe(String(checked))
  })
})
