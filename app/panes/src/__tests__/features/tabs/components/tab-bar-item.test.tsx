import { fireEvent, render, screen } from '@testing-library/react'
import { describe, it, expect, vi } from 'vitest'
import TabBarItem from '@/features/tabs/components/tab-bar-item'
import type { EditorContent } from '@/features/panes/types/editor-content'
import { bufferSession } from '@/entries/buffer-session'

vi.mock('@/features/file-explorer/components/file-explorer-icon', () => ({
  FileExplorerIcon: () => <span data-testid="file-icon" />,
}))

const editorBuffer: EditorContent = {
  id: 'buf-1',
  type: 'editor',
  authority: 'workspace',
  path: '/project/bar.ts',
  name: 'bar.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

const shared = {
  displayName: 'bar.ts',
  index: 0,
  isDraggedTab: false,
  onDoubleClick: () => {},
  onContextMenu: () => {},
  onKeyDown: () => {},
  handleTabClose: () => {},
  handleTabPin: () => {},
}

describe('TabBarItem', () => {
  it.each([
    ['an uncloseable tab', { ...editorBuffer, isUncloseable: true }, true, false, 'bar.ts'],
    ['an inactive dirty tab', { ...editorBuffer, isDirty: true }, false, true, 'bar.ts (unsaved)'],
    ['a tab without a read-only reason', editorBuffer, true, true, 'bar.ts'],
  ])('renders %s', (_name, buffer, isActive, hasClose, label) => {
    render(<TabBarItem buffer={buffer} isActive={isActive} {...shared} />)
    expect(screen.getByRole('tab', { name: label })).toBeInTheDocument()
    expect(screen.queryAllByRole('button').length > 0).toBe(hasClose)
  })

  it('marks the tab read-only while the shell names a reason', () => {
    bufferSession.setState({ readOnlyReason: 'Read-only: this branch is locked' })
    render(<TabBarItem buffer={editorBuffer} isActive {...shared} />)

    expect(screen.getByRole('tab', { name: 'bar.ts (read-only)' })).toBeInTheDocument()
    bufferSession.setState({ readOnlyReason: null })
  })
})

describe('TabBarItem title', () => {
  it('exposes the full title of a long tab to assistive tech and the hover tooltip', async () => {
    const title = 'Crowbar - Bring your own agent. Keep your own context. Always.'
    const browserBuffer = {
      id: 'b-1',
      type: 'browser',
      url: 'https://crowbar.test',
      name: title,
      path: 'browser://b-1',
      isPinned: false,
      isPreview: false,
      workspaceId: 'w1',
    } as const
    render(<TabBarItem buffer={browserBuffer} isActive {...shared} displayName={title} />)

    const tab = screen.getByRole('tab', { name: title })
    expect(tab.textContent).toBe(title)
    expect(screen.getAllByRole('button')).toHaveLength(1)

    fireEvent.pointerEnter(tab)
    fireEvent.mouseEnter(tab)
    fireEvent.focus(tab)
    expect(
      await screen.findByText(title, { selector: '[data-slot="tooltip-content"] *' }),
    ).toBeTruthy()
  })
})
