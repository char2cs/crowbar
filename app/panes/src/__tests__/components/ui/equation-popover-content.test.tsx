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

async function opened() {
  fireEvent.click(screen.getByRole('button'))
  return (await screen.findByText('Done')) !== null
}

async function closedByDone() {
  fireEvent.click(screen.getByRole('button'))
  fireEvent.click(await screen.findByText('Done'))
  await waitFor(() => expect(screen.queryByText('Done')).toBeNull())
  return true
}

async function stayedClosed() {
  fireEvent.click(screen.getByRole('button'))
  return screen.queryByText('Done') === null
}

const CASES: [string, 'edit' | 'read', () => Promise<boolean>][] = [
  ['offers a Done button beside the expression field once opened', 'edit', opened],
  ['closes when Done is pressed', 'edit', closedByDone],
  ['stays closed in a read-only document', 'read', stayedClosed],
]

describe('EquationPopoverContent', () => {
  it.each(CASES)('%s', async (_name, mode, run) => {
    renderEquation(mode)

    expect(await run()).toBe(true)
  })
})
