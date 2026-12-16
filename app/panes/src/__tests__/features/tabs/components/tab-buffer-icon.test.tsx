import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { TabBufferIcon } from '@/features/tabs/components/tab-buffer-icon'
import type { PaneContent } from '@/features/panes/types/pane-content'

vi.mock('@phosphor-icons/react', () => ({
  Globe: () => <i data-testid="globe" />,
  GitPullRequest: () => <i data-testid="review" />,
  Package: () => <i data-testid="package" />,
  Plus: () => <i data-testid="plus" />,
  TerminalWindow: () => <i data-testid="terminal" />,
}))
vi.mock('@/features/file-explorer/components/file-explorer-icon', () => ({
  FileExplorerIcon: ({ fileName }: { fileName: string }) => <i data-testid={`file ${fileName}`} />,
}))

const buffer = (content: Record<string, unknown>) =>
  ({ id: 'b1', name: 'a.ts', workspaceId: 'ws', ...content }) as PaneContent

describe('TabBufferIcon', () => {
  it.each([
    ['a branch review', buffer({ type: 'branchReview' }), 'review'],
    ['a terminal', buffer({ type: 'terminal' }), 'terminal'],
    ['a browser', buffer({ type: 'browser' }), 'globe'],
    ['a new tab page', buffer({ type: 'newTabPage' }), 'plus'],
    ['the marketplace', buffer({ type: 'editor', path: 'extensions://marketplace' }), 'package'],
    ['a file', buffer({ type: 'editor', path: '/a.ts' }), 'file a.ts'],
  ])('draws the icon of %s', (_, content, testId) => {
    render(<TabBufferIcon buffer={content} />)
    expect(screen.getByTestId(testId)).toBeInTheDocument()
  })
})
