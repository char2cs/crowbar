import { render, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { readDocument } = vi.hoisted(() => ({ readDocument: vi.fn() }))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocument,
}))

import { HtmlPreviewView } from '@/features/editor/components/html/html-preview-view'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'

const WORKSPACE_DOC = workspaceRef('ws-1', 'site/index.html')
const HOST_DOC: DocumentRef = { authority: 'host', path: '/home/u/index.html' }

const frameOf = (container: HTMLElement) => container.querySelector('iframe') as HTMLIFrameElement

beforeEach(() => {
  readDocument.mockReset()
  readDocument.mockImplementation(async (ref: DocumentRef) => ({ ref, text: 'png-bytes' }))
})

describe('HtmlPreviewView', () => {
  it.each([
    [
      'a script-enabled sandbox for a workspace file',
      WORKSPACE_DOC,
      'allow-scripts allow-forms allow-popups allow-modals',
    ],
    ['a locked sandbox for a host file', HOST_DOC, ''],
  ])('shows the built document in %s', async (_, doc, sandbox) => {
    const { container } = render(<HtmlPreviewView doc={doc} content="<h1>own</h1>" />)
    await waitFor(() => expect(frameOf(container).getAttribute('srcdoc')).toContain('<h1>own</h1>'))
    expect(frameOf(container).getAttribute('sandbox')).toBe(sandbox)
  })

  it('inlines a sibling image of the workspace file as a data url', async () => {
    const { container } = render(
      <HtmlPreviewView doc={WORKSPACE_DOC} content='<img src="logo.png">' />,
    )
    await waitFor(() =>
      expect(frameOf(container).getAttribute('srcdoc')).toContain(
        `data:image/png;base64,${btoa('png-bytes')}`,
      ),
    )
    expect(readDocument).toHaveBeenCalledWith(workspaceRef('ws-1', 'site/logo.png'))
  })

  it('does not read assets without a document', async () => {
    const { container } = render(<HtmlPreviewView doc={null} content='<img src="logo.png">' />)
    await waitFor(() => expect(frameOf(container).getAttribute('srcdoc')).toContain('logo.png'))
    expect(readDocument).not.toHaveBeenCalled()
  })

  it('follows new content', async () => {
    const { container, rerender } = render(<HtmlPreviewView doc={null} content="<p>one</p>" />)
    await waitFor(() => expect(frameOf(container).getAttribute('srcdoc')).toContain('one'))
    rerender(<HtmlPreviewView doc={null} content="<p>two</p>" />)
    await waitFor(() => expect(frameOf(container).getAttribute('srcdoc')).toContain('two'))
  })
})
