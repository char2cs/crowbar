import { Popover as PopoverPrimitive } from '@base-ui/react/popover'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { TableToolbarShell } from '@/components/ui/table/toolbar/table-toolbar-shell'

describe('TableToolbarShell', () => {
  it('shows its children inside a popup toolbar', async () => {
    render(
      <PopoverPrimitive.Root open modal={false}>
        <TableToolbarShell>
          <button>Merge</button>
        </TableToolbarShell>
      </PopoverPrimitive.Root>,
    )

    expect(await screen.findByRole('dialog')).toContainElement(
      screen.getByRole('button', { name: 'Merge' }),
    )
  })

  it('keeps the toolbar out of the editable content', async () => {
    render(
      <PopoverPrimitive.Root open modal={false}>
        <TableToolbarShell>
          <button>Merge</button>
        </TableToolbarShell>
      </PopoverPrimitive.Root>,
    )

    expect(await screen.findByRole('dialog')).toHaveAttribute('contenteditable', 'false')
  })
})
