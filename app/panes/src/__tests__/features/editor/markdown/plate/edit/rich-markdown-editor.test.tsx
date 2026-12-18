import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { RichMarkdownEditor } from '@/features/editor/markdown/plate/edit/rich-markdown-editor'
import type { RichMarkdownDocument } from '@/features/editor/markdown/plate/source/rich-markdown-document'

InputEvent.prototype.getTargetRanges = () => []

function document_(overrides: Partial<RichMarkdownDocument>): RichMarkdownDocument {
  return {
    scrollKey: 'k',
    content: '# Hello\n\nWorld.\n',
    write: vi.fn(),
    holdPending: () => () => {},
    asset: null,
    linkWorkspace: null,
    readOnly: false,
    ...overrides,
  }
}

describe('RichMarkdownEditor', () => {
  it('renders the content as rich text', () => {
    render(<RichMarkdownEditor {...document_({})} />)
    expect(screen.getByText('Hello')).toBeInTheDocument()
  })

  it.each([
    ['writable', false, 'true'],
    ['read-only', true, 'false'],
  ])('is %s when readOnly is %s', (_name, readOnly, editable) => {
    render(<RichMarkdownEditor {...document_({ readOnly })} />)
    const textbox = screen.getByText('Hello').closest('[contenteditable]')
    expect(textbox).toHaveAttribute('contenteditable', editable)
  })

  it('shows the frontmatter above the body', () => {
    render(<RichMarkdownEditor {...document_({ content: '---\ntitle: T\n---\n\n# Body\n' })} />)
    expect(screen.getByText(/title: T/)).toBeInTheDocument()
  })

  it('shows the placeholder for an empty document', async () => {
    render(<RichMarkdownEditor {...document_({ content: '' })} />)
    expect(await screen.findByText('Write…')).toBeInTheDocument()
  })
})
