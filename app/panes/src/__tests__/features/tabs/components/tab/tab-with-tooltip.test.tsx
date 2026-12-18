import { render, screen } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { TabWithTooltip } from '@/features/tabs/components/tab/tab-with-tooltip'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { bufferSession } from '@/entries/buffer/buffer-session'

vi.mock('@/features/file-explorer/components/file-explorer-icon', () => ({
  FileExplorerIcon: () => <span data-testid="file-icon" />,
}))

const editor: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  path: '/p/bar.ts',
  name: 'bar.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

describe('TabWithTooltip', () => {
  it.each([
    ['a shell reason', 'Read-only: this branch is locked', 'bar.ts (read-only)'],
    ['no shell reason', null, 'bar.ts'],
  ])('labels a tab under %s', (_name, readOnlyReason, label) => {
    bufferSession.setState({ readOnlyReason })
    render(<TabWithTooltip buffer={editor} displayName="bar.ts" isActive isDraggedTab={false} />)
    expect(screen.getByRole('tab', { name: label })).toBeInTheDocument()
    bufferSession.setState({ readOnlyReason: null })
  })
})
