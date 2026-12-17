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

async function open() {
  fireEvent.click(screen.getByRole('button'))
  return (await screen.findAllByRole('textbox')).length
}

function typeset(container: HTMLElement) {
  return (
    container.querySelector('.katex') !== null && screen.queryByText('Add a Tex equation') === null
  )
}

function invites(container: HTMLElement) {
  return (
    screen.queryByText('Add a Tex equation') !== null && container.querySelector('.katex') === null
  )
}

const CASES: [string, string, (container: HTMLElement) => Promise<unknown>, unknown][] = [
  ['typesets a written expression', 'x^2', async (c) => typeset(c), true],
  ['invites the writer to add one when empty', '', async (c) => invites(c), true],
  ['opens an editor for the expression when clicked', 'x^2', async () => open(), 2],
]

describe('EquationElement', () => {
  it.each(CASES)('%s', async (_name, expression, observe, expected) => {
    const { container } = renderEquation(expression)

    expect(await observe(container)).toBe(expected)
  })
})
