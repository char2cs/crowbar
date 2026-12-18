import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic/basic-marks-kit'
import { LinkKit } from '@/components/editor/plugins/inline/link-kit'
import { MathKit } from '@/components/editor/plugins/insert/math-kit'
import { FloatingToolbarButtons } from '@/components/ui/floating-toolbar/floating-toolbar-buttons'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

const ALL_BUTTONS = 7

type Mode = 'editable' | 'readOnly'

function renderButtons(mode: Mode) {
  const editor = createPlateEditor({
    plugins: [...BasicMarksKit, ...LinkKit, ...MathKit],
    value: [{ type: 'p', children: [{ text: 'text' }] }],
  })

  const view = render(
    <TooltipProvider>
      <Plate editor={editor} readOnly={mode === 'readOnly'}>
        <Toolbar>
          <FloatingToolbarButtons />
        </Toolbar>
      </Plate>
    </TooltipProvider>,
  )

  return { ...view, editor }
}

function countButtons() {
  return screen.queryAllByRole('button').length
}

function boldText() {
  const { editor } = renderButtons('editable')
  act(() => editor.tf.select([]))
  fireEvent.click(screen.getAllByRole('button')[0])
  return editor.api.node([0, 0])?.[0]
}

describe('FloatingToolbarButtons', () => {
  it.each<[string, Mode, number]>([
    ['offers the five marks, the equation and the link when editable', 'editable', ALL_BUTTONS],
    ['draws nothing in a read-only document', 'readOnly', 0],
  ])('%s', (_name, mode, expected) => {
    renderButtons(mode)

    expect(countButtons()).toBe(expected)
  })

  it('applies bold to the selection from the first button', () => {
    expect(boldText()).toMatchObject({ text: 'text', bold: true })
  })
})
