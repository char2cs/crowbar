import { resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { NewTabView } from '@/features/panes/components/content/new-tab-view'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import * as openDocumentModule from '@/features/editor/documents/open/open-document'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'

const openUntitled = vi.spyOn(openDocumentModule, 'openUntitledDocument').mockResolvedValue('')

const ensurePaneChatThenOpen = vi.hoisted(() => vi.fn())
const openContent = vi.hoisted(() => vi.fn())

vi.mock('@/features/panes/lib/pane-command-actions', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/panes/lib/pane-command-actions')>()),
  ensurePaneChatThenOpen,
}))
vi.mock('@/features/workspace/stores/hooks/use-buffer-store', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/workspace/stores/hooks/use-buffer-store')>()),
  useBufferActions: () => ({ openContent }),
}))

describe('NewTabView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetWindowPaneStoreForTests()
    resetEntities()
    resetKnownThreads()
    ensurePaneChatThenOpen.mockImplementation(
      (ws: string, _pane, open: (p: string, w: string) => void) => open('pane-x', ws),
    )
  })

  it('without a resolved workspace shows only the decorative logo', () => {
    const { container } = render(<NewTabView paneId={ROOT_PANE_ID} wsId={null} />)
    expect(screen.queryAllByRole('button')).toHaveLength(0)
    const svgs = container.querySelectorAll('svg')
    expect(svgs).toHaveLength(1)
    expect(svgs[0]).toHaveAttribute('aria-hidden', 'true')
  })

  it('offers its actions for a workspace', () => {
    render(<NewTabView paneId={ROOT_PANE_ID} wsId="w1" />)
    expect(screen.getAllByRole('button').map((b) => b.textContent)).toEqual([
      'New Terminal',
      'New File',
    ])
  })

  it.each([
    [
      'New Terminal',
      undefined,
      () =>
        expect(openContent).toHaveBeenLastCalledWith(
          { type: 'terminal', workspaceId: 'w1' },
          { paneId: 'pane-x' },
        ),
    ],
    [
      'New File',
      undefined,
      () => expect(openUntitled).toHaveBeenLastCalledWith('w1', 'pane-x', undefined),
    ],
    [
      'New Terminal',
      'page-1',
      () =>
        expect(openContent).toHaveBeenLastCalledWith(
          { type: 'terminal', workspaceId: 'w1' },
          { paneId: 'pane-x', replaceTabId: 'page-1' },
        ),
    ],
    [
      'New File',
      'page-1',
      () => expect(openUntitled).toHaveBeenLastCalledWith('w1', 'pane-x', 'page-1'),
    ],
  ])('%s through the pane-chat guard replaces %s', async (name, replaceTabId, expectOpened) => {
    render(<NewTabView paneId={ROOT_PANE_ID} wsId="w1" replaceTabId={replaceTabId} />)
    await userEvent.click(screen.getByRole('button', { name }))
    expect(ensurePaneChatThenOpen).toHaveBeenCalledWith('w1', ROOT_PANE_ID, expect.any(Function))
    expectOpened()
  })
})
