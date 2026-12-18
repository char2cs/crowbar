import { render, screen } from '@testing-library/react'
import type { PlateElementProps } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { TodoLi } from '@/components/ui/todo/todo-li'

function renderLi(element: { checked: boolean }, badge?: string) {
  const props = { children: 'task', element } as unknown as PlateElementProps

  return render(<TodoLi {...props} lineBreakBadge={badge} />)
}

describe('TodoLi', () => {
  it.each([[true], [false]])('renders its children as a list item (checked=%s)', (checked) => {
    renderLi({ checked })

    expect(screen.getByRole('listitem')).toHaveTextContent('task')
  })

  it('renders the line break badge after the children', () => {
    renderLi({ checked: false }, '↵')

    expect(screen.getByRole('listitem')).toHaveTextContent('task↵')
  })
})
