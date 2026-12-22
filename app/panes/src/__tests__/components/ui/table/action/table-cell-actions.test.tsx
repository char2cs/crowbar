import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TableCellActions } from '@/components/ui/table/action/table-cell-actions'

function renderActions(props: Partial<React.ComponentProps<typeof TableCellActions>>) {
  const defaults = { canMerge: false, canSplit: false }

  return renderTable({
    children: (
      <Toolbar>
        <TableCellActions {...defaults} {...props} />
      </Toolbar>
    ),
  })
}

describe('TableCellActions', () => {
  it('always offers colour and border menus', () => {
    renderActions({})

    expect(screen.getAllByRole('button')).toHaveLength(2)
  })

  it.each([
    [{ canMerge: true }, 'onMerge'],
    [{ canSplit: true }, 'onSplit'],
  ] as const)('adds a button that calls %s', (flags, handler) => {
    const onAction = vi.fn()
    renderActions({ ...flags, [handler]: onAction })

    const buttons = screen.getAllByRole('button')
    fireEvent.click(buttons[1] as HTMLElement)

    expect(buttons).toHaveLength(3)
    expect(onAction).toHaveBeenCalledTimes(1)
  })

  it.each([[{ canMerge: true }], [{ canSplit: true }]] as const)(
    'hides the action for %o without a handler',
    (flags) => {
      renderActions(flags)

      expect(screen.getAllByRole('button')).toHaveLength(2)
    },
  )

  it('renders extra children after the actions', () => {
    renderActions({ children: <button>Extra</button> })

    expect(screen.getByRole('button', { name: 'Extra' })).toBeInTheDocument()
  })
})
