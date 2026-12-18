import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { BoldPlugin } from '@platejs/basic-nodes/react'
import { EventEditorStore, Plate, PlateContent, usePlateEditor } from 'platejs/react'
import type { PlateEditor } from 'platejs/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { MarkFloatingToolbarKit } from '@/components/editor/plugins/inline/mark-floating-toolbar-kit'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

let editor: PlateEditor

function Composer() {
  editor = usePlateEditor({
    plugins: [BoldPlugin, ...MarkFloatingToolbarKit],
    value: [{ type: 'p', children: [{ text: 'hello' }] }],
  })
  return (
    <TooltipProvider>
      <Plate editor={editor}>
        <PlateContent />
      </Plate>
    </TooltipProvider>
  )
}

function pageKeyboard(event: 'focus' | 'blur') {
  vi.spyOn(document, 'hasFocus').mockReturnValue(event === 'focus')
  act(() => {
    fireEvent(window, new Event(event))
  })
}

async function selectText() {
  render(<Composer />)
  act(() => {
    screen.getByRole('textbox').focus()
    EventEditorStore.set('focus', editor.id)
    editor.tf.select({ path: [0, 0], offset: 0 })
  })
  act(() => {
    editor.tf.select({ anchor: { path: [0, 0], offset: 0 }, focus: { path: [0, 0], offset: 5 } })
  })
}

describe('FloatingToolbar', () => {
  afterEach(() => vi.restoreAllMocks())

  it('leaves with the keyboard when the page loses it and returns with it', async () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    await selectText()
    await waitFor(() => expect(screen.getByRole('toolbar')).toBeInTheDocument())

    pageKeyboard('blur')
    await waitFor(() => expect(screen.queryByRole('toolbar')).not.toBeInTheDocument())

    pageKeyboard('focus')
    await waitFor(() => expect(screen.getByRole('toolbar')).toBeInTheDocument())
  })
})
