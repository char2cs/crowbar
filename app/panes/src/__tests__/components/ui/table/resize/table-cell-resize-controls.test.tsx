import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TableCellResizeControls } from '@/components/ui/table/resize/table-cell-resize-controls'
import { TableResizeContext } from '@/components/ui/table/resize/use-table-resize-controller'

type Controller = NonNullable<React.ContextType<typeof TableResizeContext>>

function renderControls(
  position: { colIndex: number; rowIndex: number },
  disableMarginLeft = false,
) {
  const controller: Controller = {
    clearResizePreview: vi.fn(),
    disableMarginLeft,
    setResizePreview: vi.fn(),
    startResize: vi.fn(),
  }
  const { container } = render(
    <TableResizeContext.Provider value={controller}>
      <TableCellResizeControls {...position} />
    </TableResizeContext.Provider>,
  )

  return { controller, handles: [...container.querySelectorAll('[contenteditable=false] > div')] }
}

describe('TableCellResizeControls', () => {
  it.each([
    [{ colIndex: 0, rowIndex: 0 }, false, 3],
    [{ colIndex: 0, rowIndex: 0 }, true, 2],
    [{ colIndex: 2, rowIndex: 1 }, false, 2],
  ])('for %o with disableMarginLeft=%s renders %i handles', (position, disabled, count) => {
    expect(renderControls(position, disabled).handles).toHaveLength(count)
  })

  it.each([
    [0, 'right'],
    [1, 'bottom'],
    [2, 'left'],
  ])('handle %i starts a %s resize identified by cell and side', (index, direction) => {
    const { controller, handles } = renderControls({ colIndex: 0, rowIndex: 3 })

    fireEvent.pointerDown(handles[index] as Element)

    expect(controller.startResize).toHaveBeenCalledWith(expect.anything(), {
      colIndex: 0,
      direction,
      handleKey: `${direction}:3:0`,
      rowIndex: 3,
    })
  })

  it('previews on enter and clears the preview on leave', () => {
    const { controller, handles } = renderControls({ colIndex: 1, rowIndex: 0 })

    fireEvent.pointerEnter(handles[0] as Element)
    fireEvent.pointerLeave(handles[0] as Element)

    expect(controller.setResizePreview).toHaveBeenCalledTimes(1)
    expect(controller.clearResizePreview).toHaveBeenCalledWith('right:0:1')
  })
})
