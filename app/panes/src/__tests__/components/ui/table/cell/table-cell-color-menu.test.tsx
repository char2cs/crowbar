import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'
import { TABLE_CELL_COLORS } from '@/components/ui/table/cell/table-cell-colors'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TableCellColorMenu } from '@/components/ui/table/cell/table-cell-color-menu'

function firstCell(editor: PlateEditor) {
  const table = editor.children[0] as { children: { children: { background?: string }[] }[] }
  return table.children[0]?.children[0]
}

function renderMenu() {
  let editor: PlateEditor | undefined
  renderTable({
    children: (
      <Toolbar>
        <TableCellColorMenu tooltip="Background color">
          <span>paint</span>
        </TableCellColorMenu>
      </Toolbar>
    ),
    onEditor: (instance) => (editor = instance),
  })
  const ready = editor as PlateEditor
  act(() => ready.tf.select({ offset: 0, path: [0, 0, 0, 0, 0] }))

  return ready
}

function menuItems() {
  return [...document.querySelectorAll<HTMLElement>('[role=menuitem]')]
}

function openMenu() {
  fireEvent.click(screen.getByRole('button'))
}

describe('TableCellColorMenu', () => {
  it('stays closed until its trigger is used', () => {
    renderMenu()

    expect(screen.queryByText('Colors')).not.toBeInTheDocument()
  })

  it('lists the colours and a clear action when opened', async () => {
    renderMenu()
    openMenu()

    expect(await screen.findByText('Colors')).toBeInTheDocument()
    expect(screen.getByText('Clear')).toBeInTheDocument()
    expect(menuItems()).toHaveLength(TABLE_CELL_COLORS.length + 1)
  })

  it.each([[0], [1], [5]])('paints with swatch %i and closes', async (index) => {
    const editor = renderMenu()
    openMenu()
    await screen.findByText('Colors')

    fireEvent.click(menuItems()[index] as HTMLElement)

    expect(firstCell(editor).background).toBe(TABLE_CELL_COLORS[index]?.value)
    await waitFor(() => expect(screen.queryByText('Colors')).not.toBeInTheDocument())
  })

  it('clears the background of the cell holding the selection', async () => {
    const editor = renderMenu()
    openMenu()
    await screen.findByText('Colors')
    fireEvent.click(menuItems()[0] as HTMLElement)
    expect(firstCell(editor).background).toBe(TABLE_CELL_COLORS[0]?.value)
    await waitFor(() => expect(screen.queryByText('Colors')).not.toBeInTheDocument())
    openMenu()

    fireEvent.click(await screen.findByText('Clear'))

    expect(firstCell(editor).background).toBeUndefined()
  })
})
