import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { MathKit } from '@/components/editor/plugins/insert/math-kit'

const equation = (texExpression: string) => ({
  type: 'inline_equation',
  texExpression,
  children: [{ text: '' }],
})

const paragraph = (texExpression: string) => ({
  type: 'p',
  children: [{ text: 'before ' }, equation(texExpression), { text: ' after' }],
})

function renderEquation(texExpression: string) {
  const editor = createPlateEditor({ plugins: MathKit, value: [paragraph(texExpression)] })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
}

it.each([
  ['', true],
  ['x^2', false],
])('with expression %j it invites a new equation: %s', (tex, invites) => {
  renderEquation(tex)
  expect(screen.queryByText('New equation') !== null).toBe(invites)
})

it('renders a filled expression with KaTeX', () => {
  renderEquation('x^2')
  expect(document.querySelector('.katex')).not.toBeNull()
})

it('keeps the text around it', () => {
  renderEquation('x^2')
  expect(screen.getByText(/before/)).toBeInTheDocument()
  expect(screen.getByText(/after/)).toBeInTheDocument()
})
