import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createPlateEditor, Plate } from 'platejs/react'
import { Popover } from '@/components/ui/popover/popover'
import { SingleCellToolbarContent } from '@/components/ui/table/toolbar/single-cell-toolbar-content'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

function handlers() {
  return {
    deleteTableButtonProps: { onClick: vi.fn(), 'aria-label': 'Delete table' },
    onDeleteColumn: vi.fn(),
    onDeleteRow: vi.fn(),
    onInsertColumnAfter: vi.fn(),
    onInsertColumnBefore: vi.fn(),
    onInsertRowAfter: vi.fn(),
    onInsertRowBefore: vi.fn(),
    onSplit: vi.fn(),
  }
}

function renderContent({ canSplit }: { canSplit: boolean }) {
  const given = handlers()
  render(
    <TooltipProvider>
      <Plate editor={createPlateEditor()}>
        <Popover open>
          <SingleCellToolbarContent canSplit={canSplit} handlers={given} />
        </Popover>
      </Plate>
    </TooltipProvider>,
  )
  return given
}

async function toolbarButtons() {
  await screen.findByRole('button', { name: 'Delete table' })
  return screen.getAllByRole('button')
}

it.each([
  ['inserts a row before', 0, 'onInsertRowBefore'],
  ['inserts a row after', 1, 'onInsertRowAfter'],
  ['deletes the row', 2, 'onDeleteRow'],
  ['inserts a column before', 3, 'onInsertColumnBefore'],
  ['inserts a column after', 4, 'onInsertColumnAfter'],
  ['deletes the column', 5, 'onDeleteColumn'],
] as const)(
  '%s through the action at position %i from the row actions',
  async (_name, offset, handler) => {
    const given = renderContent({ canSplit: false })
    const buttons = await toolbarButtons()
    await userEvent.click(buttons[buttons.length - 6 + offset] as HTMLElement)
    expect(given[handler]).toHaveBeenCalledOnce()
  },
)

it('deletes the table through the delete table button props', async () => {
  const given = renderContent({ canSplit: false })
  await userEvent.click(await screen.findByRole('button', { name: 'Delete table' }))
  expect(given.deleteTableButtonProps.onClick).toHaveBeenCalledOnce()
})

it.each([
  [true, 10],
  [false, 9],
])('with canSplit %s it draws %i buttons', async (canSplit, count) => {
  renderContent({ canSplit })
  expect(await toolbarButtons()).toHaveLength(count)
})

it('splits the cell through the split action', async () => {
  const given = renderContent({ canSplit: true })
  const buttons = await toolbarButtons()
  await userEvent.click(buttons[1] as HTMLElement)
  expect(given.onSplit).toHaveBeenCalledOnce()
})
