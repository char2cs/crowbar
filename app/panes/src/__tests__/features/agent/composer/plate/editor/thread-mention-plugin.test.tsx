import { createRef } from 'react'
import { act, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

const LEDGER = { threadId: 't2', name: 'Explain [the] ledger' }

function draw(markdown: string) {
  const ref = createRef<ChatMarkdownEditorHandle>()
  let editor: PlateEditor | undefined
  function Grab() {
    editor = useEditorRef()
    return null
  }
  render(
    <PlateController>
      <ChatMarkdownAssetProvider wsId="t1">
        <ChatMarkdownEditor
          ref={ref}
          placeholder=""
          ariaLabel="Message the agent"
          onShapeChange={vi.fn()}
          onKeyDown={vi.fn()}
        />
      </ChatMarkdownAssetProvider>
      <Grab />
    </PlateController>,
  )
  act(() => ref.current?.setMarkdown(markdown))
  return { handle: ref.current!, editor: () => editor! }
}

describe('a mentioned thread in the composer', () => {
  it('takes the place of the typed @ as one piece that carries the id', async () => {
    const { handle } = draw('go on from @led')
    act(() => handle.completeMention(LEDGER))

    expect(handle.getMarkdown().trim()).toBe('go on from [Explain \\[the\\] ledger](chats/t2)')
    const shown = await screen.findByText(LEDGER.name)
    expect(shown.closest('[contenteditable]')).toHaveAttribute('contenteditable', 'false')
    act(() => handle.typeIn('now'))
    expect(handle.getMarkdown()).toBe('go on from [Explain \\[the\\] ledger](chats/t2) now')
  })

  it.each([
    ['a mention goes as a whole', 'see [Ledger](chats/t2)', 'see'],
    ['another link loses a letter', 'see [Ledger](https://a.b)', 'see [Ledge](https://a.b)'],
  ])('on backspace %s', (_, before, after) => {
    const { handle, editor } = draw(before)
    act(() => editor().tf.deleteBackward('character'))
    expect(handle.getMarkdown().trim()).toBe(after)
  })
})
