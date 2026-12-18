import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { documentText, findEditorBuffer } = vi.hoisted(() => ({
  documentText: vi.fn(),
  findEditorBuffer: vi.fn(),
}))
vi.mock('@/features/editor/documents/model/document-text', () => ({ documentText }))
vi.mock('@/features/editor/lib/buffer/buffer-save', () => ({ findEditorBuffer }))

import { MarkdownViewToggle } from '@/features/editor/markdown/plate/view/markdown-view-toggle'
import {
  selectMarkdownView,
  useMarkdownViewStore,
} from '@/features/editor/markdown/plate/view/markdown-view-store'
import { workspaceRef } from '@/lib/api/document/documents'

beforeEach(() => {
  vi.clearAllMocks()
  useMarkdownViewStore.setState({ views: {} })
})

describe('MarkdownViewToggle', () => {
  it('flips the view and primes the document text of the buffer', async () => {
    findEditorBuffer.mockReturnValue({ authority: 'workspace', workspaceId: 'ws-1', path: 'a.md' })
    render(<MarkdownViewToggle bufferId="b1" />)

    await userEvent.click(screen.getByRole('button', { name: 'View markdown source' }))

    expect(documentText).toHaveBeenCalledExactlyOnceWith(workspaceRef('ws-1', 'a.md'))
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe('source')
    expect(screen.getByRole('button', { name: 'View rich editor' })).toBeInTheDocument()
  })

  it('still flips the view when the buffer is gone', async () => {
    findEditorBuffer.mockReturnValue(null)
    render(<MarkdownViewToggle bufferId="b1" />)

    await userEvent.click(screen.getByRole('button'))

    expect(documentText).not.toHaveBeenCalled()
    expect(selectMarkdownView('b1')(useMarkdownViewStore.getState())).toBe('source')
  })
})
