import { Popover as PopoverPrimitive } from '@base-ui/react/popover'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { TableToolbarAnchor } from '@/components/ui/table/toolbar/table-toolbar-anchor'
import { TableToolbarPopoverContent } from '@/components/ui/table/toolbar/table-toolbar-popover-content'

describe('TableToolbarPopoverContent', () => {
  it.each([[null], [document.body]])('renders its child in a popup (anchor=%s)', async (anchor) => {
    render(
      <TableToolbarAnchor.Provider value={anchor}>
        <PopoverPrimitive.Root open modal={false}>
          <TableToolbarPopoverContent>
            <div>toolbar body</div>
          </TableToolbarPopoverContent>
        </PopoverPrimitive.Root>
      </TableToolbarAnchor.Provider>,
    )

    expect(await screen.findByText('toolbar body')).toBeInTheDocument()
  })
})
