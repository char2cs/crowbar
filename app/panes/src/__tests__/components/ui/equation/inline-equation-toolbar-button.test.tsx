import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { MathKit } from '@/components/editor/plugins/insert/math-kit'
import { InlineEquationToolbarButton } from '@/components/ui/equation/inline-equation-toolbar-button'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

const caret = { path: [0, 0], offset: 0 }

it('inserts an inline equation at the caret', async () => {
  const editor = createPlateEditor({
    plugins: MathKit,
    value: [{ type: 'p', children: [{ text: 'text' }] }],
    selection: { anchor: caret, focus: caret },
  })
  render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Toolbar>
          <InlineEquationToolbarButton />
        </Toolbar>
        <PlateContent />
      </Plate>
    </TooltipProvider>,
  )
  await userEvent.click(screen.getByRole('button'))
  const inlines = editor.children[0]?.children.filter(
    (node) => 'type' in node && node.type === 'inline_equation',
  )
  expect(inlines).toHaveLength(1)
})
