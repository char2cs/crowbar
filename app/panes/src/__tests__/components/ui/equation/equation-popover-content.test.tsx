import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BlockSelectionPlugin } from '@platejs/selection/react'
import { MathKit } from '@/components/editor/plugins/insert/math-kit'

function renderEquation(mode: 'edit' | 'read' = 'edit') {
  const readOnly = mode === 'read'
  const editor = createPlateEditor({
    plugins: [...MathKit, BlockSelectionPlugin],
    value: [{ type: 'equation', id: 'eq1', texExpression: 'x^2', children: [{ text: '' }] }],
  })

  return render(
    <Plate editor={editor} readOnly={readOnly}>
      <PlateContent readOnly={readOnly} />
    </Plate>,
  )
}

describe('EquationPopoverContent', () => {
  it.each([
    {
      name: 'offers a Done button beside the expression field once opened',
      mode: 'edit' as const,
      opens: true,
    },
    { name: 'stays closed in a read-only document', mode: 'read' as const, opens: false },
  ])('$name', async ({ mode, opens }) => {
    renderEquation(mode)

    fireEvent.click(screen.getByRole('button'))

    const done = opens ? await screen.findByText('Done') : screen.queryByText('Done')
    expect(done !== null).toBe(opens)
  })

  it('closes when Done is pressed', async () => {
    renderEquation('edit')
    fireEvent.click(screen.getByRole('button'))

    fireEvent.click(await screen.findByText('Done'))

    await waitFor(() => expect(screen.queryByText('Done')).toBeNull())
  })
})
