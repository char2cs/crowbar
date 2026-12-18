import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ToolbarGroup } from '@/components/ui/toolbar/toolbar-group'

describe('ToolbarGroup', () => {
  it.each([['Bold'], ['Italic']])(
    'renders its children (%s) next to a vertical separator',
    (label) => {
      render(
        <ToolbarGroup>
          <button>{label}</button>
        </ToolbarGroup>,
      )

      expect(screen.getByRole('button', { name: label })).toBeInTheDocument()
      expect(screen.getByRole('separator')).toHaveAttribute('aria-orientation', 'vertical')
    },
  )
})
