import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { MathKit } from '@/components/editor/plugins/math-kit'

function renderEquation(texExpression: string) {
  const editor = createPlateEditor({
    plugins: MathKit,
    value: [{ type: 'equation', texExpression, children: [{ text: '' }] }],
  })

  return render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
}

describe('EquationElement', () => {
  it('typesets a written expression', () => {
    const { container } = renderEquation('x^2')

    expect(container.querySelector('.katex')).not.toBeNull()
    expect(screen.queryByText('Add a Tex equation')).toBeNull()
  })

  it('invites the writer to add one when empty', () => {
    const { container } = renderEquation('')

    expect(screen.getByText('Add a Tex equation')).toBeInTheDocument()
    expect(container.querySelector('.katex')).toBeNull()
  })

  it('opens an editor for the expression when clicked', async () => {
    renderEquation('x^2')

    fireEvent.click(screen.getByRole('button'))

    expect(await screen.findAllByRole('textbox')).toHaveLength(2)
  })
})
