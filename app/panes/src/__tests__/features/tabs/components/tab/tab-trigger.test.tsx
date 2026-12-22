import { fireEvent, render, screen } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import { TabTrigger } from '@/features/tabs/components/tab/tab-trigger'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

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

describe('TabTrigger', () => {
  it.each([
    ['an active dirty tab', true, true, false, 'bar.ts (unsaved)', false],
    ['an inactive dirty tab', false, true, false, 'bar.ts (unsaved)', true],
    ['a read-only tab', true, false, true, 'bar.ts (read-only)', false],
  ])('exposes %s', (_name, isActive, isDirty, readOnly, label, showsDot) => {
    render(
      <TabTrigger
        buffer={{ ...editor, isDirty }}
        displayName="bar.ts"
        isActive={isActive}
        isDraggedTab={false}
        readOnly={readOnly}
      />,
    )
    expect(screen.getByRole('tab', { name: label })).toBeInTheDocument()
    expect(screen.queryByLabelText('Unsaved changes') !== null).toBe(showsDot)
    resetEntities()
  })

  it('forwards clicks to the handler', () => {
    const onClick = vi.fn()
    render(
      <TabTrigger
        buffer={editor}
        displayName="bar.ts"
        isActive
        isDraggedTab={false}
        readOnly={false}
        onClick={onClick}
      />,
    )
    fireEvent.click(screen.getByRole('tab'))
    expect(onClick).toHaveBeenCalledTimes(1)
  })
})
