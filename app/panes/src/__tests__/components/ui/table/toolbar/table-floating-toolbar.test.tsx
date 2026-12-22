import { act, screen, waitFor } from '@testing-library/react'
import { EventEditorStore } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'

function focusCell(editor: PlateEditor) {
  act(() => {
    EventEditorStore.set('focus', editor.id)
    EventEditorStore.set('last', editor.id)
    editor.tf.select({ offset: 0, path: [0, 0, 0, 0, 0] })
  })
}

describe('TableFloatingToolbar', () => {
  it.each([[{}], [{ readOnly: true }]])(
    'stays closed without a selection in the table (%o)',
    (props) => {
      renderTable(props)

      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    },
  )

  it('opens a toolbar with cell, row and column actions for a cell selection', async () => {
    let editor: PlateEditor | undefined
    renderTable({ onEditor: (instance) => (editor = instance) })

    focusCell(editor as PlateEditor)

    const toolbar = await screen.findByRole('dialog')
    expect(toolbar.querySelectorAll('button').length).toBeGreaterThanOrEqual(8)
  })

  it('closes again when the selection leaves the table', async () => {
    let editor: PlateEditor | undefined
    renderTable({ onEditor: (instance) => (editor = instance) })
    focusCell(editor as PlateEditor)
    await screen.findByRole('dialog')

    act(() => editor?.tf.deselect())

    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  })
})
