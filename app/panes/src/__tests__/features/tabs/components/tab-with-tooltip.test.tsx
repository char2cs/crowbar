import { render, screen } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { TabWithTooltip } from '@/features/tabs/components/tab-with-tooltip'
import type { EditorContent } from '@/features/panes/types/pane-content'
import { resetEntities, seedRepos } from '@/__tests__/__fixtures__/sidebar-entities'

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

const lockedRepo: Parameters<typeof seedRepos>[0][number] = {
  id: 'r1',
  projectId: 'p1',
  name: 'repo',
  avatarLabel: 'R',
  avatarColor: 'r',
  workspaces: [],
  defaultWorkspaceId: 'w1',
  defaultWorkspaceStatus: 'locked',
}

describe('TabWithTooltip', () => {
  it.each([
    ['a locked workspace', true, 'bar.ts (read-only)'],
    ['an unlocked workspace', false, 'bar.ts'],
  ])('labels a tab of %s', (_name, locked, label) => {
    if (locked) seedRepos([lockedRepo])
    render(<TabWithTooltip buffer={editor} displayName="bar.ts" isActive isDraggedTab={false} />)
    expect(screen.getByRole('tab', { name: label })).toBeInTheDocument()
    resetEntities()
  })
})
