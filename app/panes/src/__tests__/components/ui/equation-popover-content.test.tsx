import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { BlockSelectionPlugin } from '@platejs/selection/react'
import { MathKit } from '@/components/editor/plugins/math-kit'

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
  it('offers a Done button beside the expression field once opened', async () => {
    renderEquation('edit')

    fireEvent.click(screen.getByRole('button'))

    expect(await screen.findByText('Done')).toBeInTheDocument()
  })

  it('closes when Done is pressed', async () => {
    renderEquation('edit')
    fireEvent.click(screen.getByRole('button'))

    fireEvent.click(await screen.findByText('Done'))

    await waitFor(() => expect(screen.queryByText('Done')).toBeNull())
  })

  it('stays closed in a read-only document', () => {
    renderEquation('read')

    fireEvent.click(screen.getByRole('button'))

    expect(screen.queryByText('Done')).toBeNull()
  })
})
