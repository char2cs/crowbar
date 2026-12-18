import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { MathKit } from '@/components/editor/plugins/insert/math-kit'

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
  it.each([
    { name: 'typesets a written expression', tex: 'x^2', typeset: true },
    { name: 'invites the writer to add one when empty', tex: '', typeset: false },
  ])('$name', ({ tex, typeset }) => {
    const { container } = renderEquation(tex)

    expect(container.querySelector('.katex') !== null).toBe(typeset)
    expect(screen.queryByText('Add a Tex equation') !== null).toBe(!typeset)
  })

  it.each([
    { tex: 'x^2', name: 'Equation x^2' },
    { tex: '', name: 'Add a Tex equation' },
  ])('names the trigger "$name"', ({ tex, name }) => {
    renderEquation(tex)

    expect(screen.getByRole('button', { name })).toBeInTheDocument()
  })

  it('opens an editor for the expression when clicked', async () => {
    renderEquation('x^2')

    fireEvent.click(screen.getByRole('button'))

    expect(await screen.findAllByRole('textbox')).toHaveLength(2)
  })
})
