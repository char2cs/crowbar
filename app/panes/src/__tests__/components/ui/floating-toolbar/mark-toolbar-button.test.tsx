import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic/basic-marks-kit'
import { MarkToolbarButton } from '@/components/ui/floating-toolbar/mark-toolbar-button'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

const everything = {
  anchor: { path: [0, 0], offset: 0 },
  focus: { path: [0, 0], offset: 4 },
}

type Leaf = { text: string; bold?: true }

const PLAIN: Leaf = { text: 'text' }
const BOLD: Leaf = { text: 'text', bold: true }

function renderButton(leaf: Leaf) {
  const editor = createPlateEditor({
    plugins: BasicMarksKit,
    value: [{ type: 'p', children: [leaf] }],
    selection: everything,
  })
  render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Toolbar>
          <MarkToolbarButton nodeType="bold" tooltip="Bold" aria-label="Bold" />
        </Toolbar>
        <PlateContent />
      </Plate>
    </TooltipProvider>,
  )
  return editor
}

it('adds the mark to the selection when it is absent', async () => {
  const editor = renderButton(PLAIN)
  await userEvent.click(screen.getByRole('button', { name: 'Bold' }))
  expect(editor.api.marks()).toMatchObject({ bold: true })
})

it('removes the mark from the selection when it is present', async () => {
  const editor = renderButton(BOLD)
  await userEvent.click(screen.getByRole('button', { name: 'Bold' }))
  expect(editor.api.marks()?.bold).toBeUndefined()
})

it.each([
  ['unmarked', PLAIN, 'false'],
  ['marked', BOLD, 'true'],
])('shows a %s selection as pressed=%s', (_name, leaf, pressed) => {
  renderButton(leaf)
  expect(screen.getByRole('button', { name: 'Bold' })).toHaveAttribute('aria-pressed', pressed)
})
