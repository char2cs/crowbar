import { Suspense } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { renderPaneContent } from '@/features/panes/components/frame/pane-content-registry'
import type { RegisteredContent } from '@/features/panes/types/view/registered-content'

vi.mock('@/features/panes/components/content/new-tab-view', () => ({
  NewTabView: (props: { paneId: string; wsId: string | null; replaceTabId?: string }) => (
    <p>{`new tab ${props.paneId} ${props.wsId} ${props.replaceTabId}`}</p>
  ),
}))
vi.mock('@/features/editor/markdown/markdown-preview', () => ({
  MarkdownPreview: ({ bufferId }: { bufferId: string }) => <p>{`markdown ${bufferId}`}</p>,
}))
vi.mock('@/features/editor/components/html/html-preview', () => ({
  HtmlPreview: ({ bufferId }: { bufferId: string }) => <p>{`html ${bufferId}`}</p>,
}))

const base = { id: 'b1', name: 'n', workspaceId: 'ws' }
const context = { isActivePane: true, paneId: 'pane-1', wsId: 'ws' }

describe('renderPaneContent', () => {
  it.each([
    ['markdownPreview', { type: 'markdownPreview', content: '', source: {} }, 'markdown b1'],
    ['htmlPreview', { type: 'htmlPreview', content: '', source: {} }, 'html b1'],
    ['newTabPage', { type: 'newTabPage' }, 'new tab pane-1 ws b1'],
  ])('renders the %s surface for its buffer', async (_, content, text) => {
    const buffer = { ...base, ...content } as RegisteredContent
    render(<Suspense fallback={null}>{renderPaneContent(buffer, context)}</Suspense>)
    expect(await screen.findByText(text)).toBeInTheDocument()
  })
})
