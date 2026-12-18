import { Popover } from '@base-ui/react/popover'
import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { createPlateEditor, Plate } from 'platejs/react'
import { TableKit } from '@/components/editor/plugins/insert/table-kit'
import { ExpandedSelectionToolbarContent } from '@/components/ui/floating-toolbar/expanded-selection-toolbar-content'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

function renderToolbar(
  props: Partial<React.ComponentProps<typeof ExpandedSelectionToolbarContent>>,
) {
  const editor = createPlateEditor({
    plugins: TableKit,
    value: [{ type: 'p', children: [{ text: '' }] }],
  })

  return render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Popover.Root open>
          <ExpandedSelectionToolbarContent canMerge={false} canSplit={false} {...props}>
            <button type="button">extra action</button>
          </ExpandedSelectionToolbarContent>
        </Popover.Root>
      </Plate>
    </TooltipProvider>,
  )
}

const BASE_BUTTONS = 3

describe('ExpandedSelectionToolbarContent', () => {
  it('holds the cell actions and the actions passed as children', () => {
    renderToolbar({})

    expect(screen.getByRole('button', { name: 'extra action' })).toBeInTheDocument()
    expect(screen.getAllByRole('button')).toHaveLength(BASE_BUTTONS)
  })

  it.each([
    ['canMerge', 'onMerge'],
    ['canSplit', 'onSplit'],
  ])('adds a button when %s is set and wires it to %s', (flag, handler) => {
    const action = vi.fn()
    renderToolbar({ [flag]: true, [handler]: action })

    const buttons = screen.getAllByRole('button')
    fireEvent.click(buttons[1])

    expect(buttons).toHaveLength(BASE_BUTTONS + 1)
    expect(action).toHaveBeenCalledOnce()
  })

  it('adds neither button when allowed but no handler is given', () => {
    renderToolbar({ canMerge: true, canSplit: true })

    expect(screen.getAllByRole('button')).toHaveLength(BASE_BUTTONS)
  })
})
