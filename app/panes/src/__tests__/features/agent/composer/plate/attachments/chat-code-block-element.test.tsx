import type { ReactNode } from 'react'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MarkdownMessage } from '@/features/agent/transcript/plate/markdown-message'
import { DndScope } from '@/features/agent/chat/dnd-scope'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/chat-composer-serialization'
import * as ExcalidrawPreviewModule from '@/features/agent/composer/plate/attachments/excalidraw-preview'

function renderWithDnd(ui: ReactNode) {
  return render(<DndScope>{ui}</DndScope>)
}

vi.mock(
  '@/features/agent/composer/plate/attachments/excalidraw-preview',
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import('@/features/agent/composer/plate/attachments/excalidraw-preview')
      >()
    return { ...actual, ExcalidrawPreview: vi.fn(actual.ExcalidrawPreview) }
  },
)

vi.mock('@excalidraw/excalidraw', () => ({
  restore: (scene: unknown) => scene,
  exportToSvg: async () => document.createElementNS('http://www.w3.org/2000/svg', 'svg'),
}))

function ComposerDraft({ md }: { md: string }) {
  const editor = usePlateEditor({ plugins: chatComposerPlugins, value: chatMarkdownToValue(md) })
  return (
    <Plate editor={editor} readOnly>
      <PlateContent readOnly />
    </Plate>
  )
}

const SCENE = JSON.stringify({ elements: [{ type: 'rectangle' }], appState: {} })
const PASTED_TEXT = '```text-attachment:AbC123xy\nsome long pasted text\n```'
const GO_BLOCK = '```go\nfunc main() {}\n```'

describe('ChatCodeBlockElement', () => {
  it.each([
    { name: 'a drag handle', button: /reorder this attachment/i },
    { name: 'a delete button', button: /remove this attachment/i },
  ])('renders $name for a text-attachment pill and none for a plain code block', ({ button }) => {
    const { unmount } = renderWithDnd(<MarkdownMessage>{PASTED_TEXT}</MarkdownMessage>)
    expect(screen.getByRole('button', { name: button })).toBeInTheDocument()
    unmount()

    renderWithDnd(<MarkdownMessage>{GO_BLOCK}</MarkdownMessage>)
    expect(screen.queryByRole('button', { name: button })).toBeNull()
  })

  it('removes the attachment when its delete button is clicked', async () => {
    renderWithDnd(<MarkdownMessage>{PASTED_TEXT}</MarkdownMessage>)

    fireEvent.click(screen.getByRole('button', { name: /remove this attachment/i }))

    await waitFor(() => expect(screen.queryByRole('button', { name: /pasted text/i })).toBeNull())
  })

  it('removing an excalidraw attachment also removes its own persisted-PNG sibling, not just the fence', async () => {
    renderWithDnd(
      <ComposerDraft
        md={`\`\`\`excalidraw:AbC123xy\n${SCENE}\n\`\`\`\n\n![diagram](chats/c1/attachments/x-diagram.png)`}
      />,
    )
    expect(document.querySelectorAll('.hidden')).toHaveLength(2)

    fireEvent.click(screen.getByRole('button', { name: /remove this attachment/i }))

    await waitFor(() => expect(screen.queryByText(/excalidraw diagram/i)).toBeNull())
    expect(document.querySelectorAll('.hidden')).toHaveLength(0)
  })

  it('wraps the drag handle in its own non-editable island, not just relying on an ancestor', () => {
    renderWithDnd(<MarkdownMessage>{PASTED_TEXT}</MarkdownMessage>)
    const handle = screen.getByRole('button', { name: /reorder this attachment/i })
    const island = handle.closest('[contenteditable="false"]')
    expect(island).not.toBeNull()
    expect(island?.classList.contains('slate-editor')).toBe(false)
  })

  it('threads the following img url through to ExcalidrawPreview as pngRef', () => {
    const md = `\`\`\`excalidraw:AbC123xy\n${SCENE}\n\`\`\`\n\n![diagram](chats/c1/attachments/diagram.png)`
    renderWithDnd(<MarkdownMessage>{md}</MarkdownMessage>)

    const lastCallProps = vi
      .mocked(ExcalidrawPreviewModule.ExcalidrawPreview)
      .mock.calls.at(-1)?.[0]
    expect(lastCallProps).toMatchObject({ pngRef: 'chats/c1/attachments/diagram.png' })
  })
})
