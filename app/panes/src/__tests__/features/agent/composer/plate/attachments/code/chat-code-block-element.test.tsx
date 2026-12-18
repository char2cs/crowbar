import type { ReactNode } from 'react'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'

function renderWithDnd(ui: ReactNode) {
  return render(<DndScope>{ui}</DndScope>)
}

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

  it('wraps the drag handle in its own non-editable island, not just relying on an ancestor', () => {
    renderWithDnd(<MarkdownMessage>{PASTED_TEXT}</MarkdownMessage>)
    const handle = screen.getByRole('button', { name: /reorder this attachment/i })
    const island = handle.closest('[contenteditable="false"]')
    expect(island).not.toBeNull()
    expect(island).not.toHaveAttribute('data-slate-editor')
  })
})
