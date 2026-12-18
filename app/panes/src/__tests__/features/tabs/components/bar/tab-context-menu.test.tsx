import { describe, it, expect, vi } from 'vitest'
import { useState, type MouseEvent } from 'react'
import { render, fireEvent, screen, waitFor } from '@testing-library/react'
import TabContextMenu from '@/features/tabs/components/bar/tab-context-menu'
import { PrimitiveDialogProvider } from '@/components/ui/primitive-dialog/primitive-dialog-provider'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

const terminal = {
  id: 'buf-term',
  type: 'terminal',
  name: 'zsh',
  sessionId: 'session-1',
  path: 'terminal://session-1',
  isPinned: false,
} as PaneContent

function TabWithMenu() {
  const [menu, setMenu] = useState<{ isOpen: boolean; buffer: PaneContent | null }>({
    isOpen: false,
    buffer: null,
  })
  function openOnContext(e: MouseEvent<HTMLButtonElement>) {
    e.preventDefault()
    setMenu({ isOpen: true, buffer: terminal })
  }
  return (
    <PrimitiveDialogProvider>
      <button onContextMenu={openOnContext}>zsh</button>
      <TabContextMenu
        isOpen={menu.isOpen}
        position={{ x: 0, y: 0 }}
        buffer={menu.buffer}
        onClose={() => setMenu((m) => ({ ...m, isOpen: false }))}
        onPin={vi.fn()}
        onCloseTab={vi.fn()}
        onCloseOthers={vi.fn()}
        onCloseAll={vi.fn()}
        onCloseToRight={vi.fn()}
      />
    </PrimitiveDialogProvider>
  )
}

const buffer: EditorContent = {
  id: 'buf-1',
  type: 'editor',
  authority: 'workspace',
  path: '/project/a.ts',
  name: 'a.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

function renderMenu(onRevealInFinder?: (path: string) => void) {
  render(
    <TabContextMenu
      isOpen
      position={{ x: 0, y: 0 }}
      buffer={buffer}
      onClose={vi.fn()}
      onPin={vi.fn()}
      onCloseTab={vi.fn()}
      onCloseOthers={vi.fn()}
      onCloseAll={vi.fn()}
      onCloseToRight={vi.fn()}
      onRevealInFinder={onRevealInFinder}
    />,
  )
}

describe('TabContextMenu', () => {
  it("Rename on a terminal tab leaves the name prompt's input focused once the menu has closed", async () => {
    render(<TabWithMenu />)
    const tab = screen.getByText('zsh')
    tab.focus()
    fireEvent.contextMenu(tab)
    fireEvent.click(await screen.findByText('Rename'))
    const input = await screen.findByPlaceholderText('Terminal name')
    await waitFor(() => expect(screen.queryByRole('menu')).not.toBeInTheDocument())
    await waitFor(() => expect(input).toHaveFocus())
    expect(tab).not.toHaveFocus()
  })

  it.each([
    ['offers Reveal in Finder when the host hands it a way to', vi.fn(), true],
    ['omits it, rather than showing a dead row, when there is no way to', undefined, false],
  ])('%s', (_name, reveal, offered) => {
    renderMenu(reveal)

    expect(screen.getByText('Copy Path')).toBeInTheDocument()
    expect(screen.queryByText('Reveal in Finder') !== null).toBe(offered)
  })
})
