import { useEffect } from 'react'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { KEYS } from 'platejs'
import { EventEditorStore, Plate, PlateContent, usePlateEditor } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { BasicBlocksKit } from '@/components/editor/plugins/basic/basic-blocks-kit'
import { SlashKit } from '@/components/editor/plugins/block/slash-kit'

const VALUE = [
  {
    type: 'p',
    children: [{ text: '' }, { type: 'slash_input', children: [{ text: '' }] }, { text: '' }],
  },
]

function Harness({ onEditor }: { onEditor: (editor: PlateEditor) => void }) {
  const editor = usePlateEditor({
    plugins: [...BasicBlocksKit, ...SlashKit],
    value: VALUE as never,
  })
  useEffect(() => {
    onEditor(editor)
  }, [editor, onEditor])

  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

function open() {
  let editor: PlateEditor | undefined
  render(<Harness onEditor={(instance) => (editor = instance)} />)
  act(() => {
    EventEditorStore.set('focus', (editor as PlateEditor).id)
    ;(editor as PlateEditor).tf.select({ offset: 0, path: [0, 1, 0] })
  })

  return editor as PlateEditor
}

describe('SlashInputElement', () => {
  it.each([
    ['Text'],
    ['Heading 1'],
    ['Bulleted list'],
    ['To-do list'],
    ['Code Block'],
    ['Table'],
    ['Blockquote'],
    ['Inline Equation'],
  ])('offers %s', async (label) => {
    open()

    expect(await screen.findByText(label)).toBeInTheDocument()
  })

  it.each([['Basic blocks'], ['Inline']])('groups items under %s', async (group) => {
    open()

    expect(await screen.findByText(group)).toBeInTheDocument()
  })

  it('turns the block into the picked type', async () => {
    const editor = open()

    fireEvent.click(await screen.findByText('Heading 1'))

    await waitFor(() => expect(editor.children[0]?.type).toBe(KEYS.h1))
  })

  it('narrows the list by what is typed', async () => {
    open()
    const input = await screen.findByRole('combobox')

    fireEvent.change(input, { target: { value: 'quote' } })

    await waitFor(() => expect(screen.queryByText('Heading 1')).not.toBeInTheDocument())
    expect(screen.getByText('Blockquote')).toBeInTheDocument()
  })
})
