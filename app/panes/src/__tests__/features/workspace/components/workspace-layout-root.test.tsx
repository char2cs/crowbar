import { render, screen } from '@testing-library/react'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

vi.mock('@/features/panes/components/split/split-view-root', () => ({
  SplitViewRoot: () => <div data-testid="split-view-root" />,
}))
vi.mock('@/features/panes/components/editor/editor-host-registry', () => ({
  EditorHostRegistry: () => <div data-testid="editor-hosts" />,
}))

const { WorkspaceLayoutRoot } =
  await import('@/features/workspace/components/workspace-layout-root')

afterEach(() => {
  setPointer('fine')
  resetWindowPaneStoreForTests()
})

describe('WorkspaceLayoutRoot', () => {
  it('lays out the split tree and editor hosts on the desktop', () => {
    render(<WorkspaceLayoutRoot />)
    expect(screen.getByTestId('split-view-root')).toBeInTheDocument()
    expect(screen.getByTestId('editor-hosts')).toBeInTheDocument()
  })

  it.each([
    [
      'shows the single-chat stage for fingers, with no splits',
      () => expect(screen.queryByTestId('split-view-root')).not.toBeInTheDocument(),
    ],
    [
      "hosts the editors the narrow page's IDE opens files into",
      () => expect(screen.getByTestId('editor-hosts')).toBeInTheDocument(),
    ],
  ])('%s', (_name, check) => {
    setPointer('coarse')
    render(<WorkspaceLayoutRoot />)
    check()
  })
})
