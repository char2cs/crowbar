import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate } from 'platejs/react'
import { BasicMarksKit } from '@/components/editor/plugins/basic-marks-kit'
import { LinkKit } from '@/components/editor/plugins/link-kit'
import { MathKit } from '@/components/editor/plugins/math-kit'
import { FloatingToolbarButtons } from '@/components/ui/floating-toolbar-buttons'
import { Toolbar } from '@/components/ui/toolbar'
import { TooltipProvider } from '@/components/ui/tooltip-provider'

const ALL_BUTTONS = 7

function renderButtons(readOnly: boolean) {
  const editor = createPlateEditor({
    plugins: [...BasicMarksKit, ...LinkKit, ...MathKit],
    value: [{ type: 'p', children: [{ text: 'text' }] }],
  })

  const view = render(
    <TooltipProvider>
      <Plate editor={editor} readOnly={readOnly}>
        <Toolbar>
          <FloatingToolbarButtons />
        </Toolbar>
      </Plate>
    </TooltipProvider>,
  )

  return { ...view, editor }
}

describe('FloatingToolbarButtons', () => {
  it('offers the five marks, the equation and the link when editable', () => {
    renderButtons(false)

    expect(screen.getAllByRole('button')).toHaveLength(ALL_BUTTONS)
  })

  it('applies bold to the selection from the first button', () => {
    const { editor } = renderButtons(false)
    act(() => editor.tf.select([]))

    fireEvent.click(screen.getAllByRole('button')[0])

    expect(editor.api.node([0, 0])?.[0]).toMatchObject({ text: 'text', bold: true })
  })

  it('draws nothing in a read-only document', () => {
    renderButtons(true)

    expect(screen.queryAllByRole('button')).toHaveLength(0)
  })
})
