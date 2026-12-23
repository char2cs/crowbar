import { useEffect } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { ListKit } from '@/components/editor/plugins/basic/list-kit'

function todo({ checked }: { checked: boolean }) {
  return [
    {
      checked,
      children: [{ text: 'task' }],
      indent: 1,
      listStyleType: 'todo',
      type: 'p',
    },
  ]
}

type HarnessProps = {
  checked: boolean
  onEditor: (editor: PlateEditor) => void
  readOnly: boolean
}

function Harness({ checked, onEditor, readOnly }: HarnessProps) {
  const editor = usePlateEditor({ plugins: ListKit, value: todo({ checked }) as never })
  useEffect(() => {
    onEditor(editor)
  }, [editor, onEditor])

  return (
    <Plate editor={editor} readOnly={readOnly}>
      <PlateContent />
    </Plate>
  )
}

function renderTodo({ checked, readOnly }: { checked: boolean; readOnly: boolean }) {
  let editor: PlateEditor | undefined
  render(
    <Harness checked={checked} readOnly={readOnly} onEditor={(instance) => (editor = instance)} />,
  )

  return editor as PlateEditor
}

describe('TodoMarker', () => {
  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('shows a checkbox reflecting checked=%s', (checked, expected) => {
    renderTodo({ checked, readOnly: false })

    expect(screen.getByRole('checkbox')).toHaveAttribute('aria-checked', expected)
  })

  it.each([
    [false, true],
    [true, false],
  ])('toggles the item from checked=%s', (checked, expected) => {
    const editor = renderTodo({ checked, readOnly: false })

    fireEvent.click(screen.getByRole('checkbox'))

    expect((editor.children[0] as { checked?: boolean }).checked).toBe(expected)
  })

  it('keeps the item as it is when read only', () => {
    const editor = renderTodo({ checked: false, readOnly: true })

    fireEvent.click(screen.getByRole('checkbox'))

    expect((editor.children[0] as { checked?: boolean }).checked).toBe(false)
  })
})
