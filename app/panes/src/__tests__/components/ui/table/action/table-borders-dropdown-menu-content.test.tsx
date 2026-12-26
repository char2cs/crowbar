import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'
import { DropdownMenu } from '@/components/ui/dropdown/dropdown-menu'
import { TableBordersDropdownMenuContent } from '@/components/ui/table/action/table-borders-dropdown-menu-content'

function renderBorders() {
  return renderTable({
    children: (
      <DropdownMenu open>
        <TableBordersDropdownMenuContent />
      </DropdownMenu>
    ),
  })
}

describe('TableBordersDropdownMenuContent', () => {
  it.each([
    ['Top Border'],
    ['Right Border'],
    ['Bottom Border'],
    ['Left Border'],
    ['No Border'],
    ['Outside Borders'],
  ])('offers the %s option', async (label) => {
    renderBorders()

    expect(await screen.findByRole('menuitemcheckbox', { name: label })).toBeInTheDocument()
  })

  it('can toggle an option without a table selection', async () => {
    renderBorders()

    fireEvent.click(await screen.findByRole('menuitemcheckbox', { name: 'Top Border' }))

    expect(screen.getByRole('menuitemcheckbox', { name: 'Top Border' })).toBeInTheDocument()
  })
})
