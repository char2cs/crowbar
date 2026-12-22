import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { NewTabView } from '@/features/panes/components/content/new-tab-view'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import * as openDocumentModule from '@/features/editor/documents/open/open-document'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'

const openUntitled = vi.spyOn(openDocumentModule, 'openUntitledDocument').mockResolvedValue('')

const ensurePaneChatThenOpen = vi.hoisted(() => vi.fn())
const openContent = vi.hoisted(() => vi.fn())
const platform = vi.hoisted(() => ({ mobile: false }))

vi.mock('@/features/panes/lib/action/pane-command-actions', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/panes/lib/action/pane-command-actions')>()),
  ensurePaneChatThenOpen,
}))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
vi.mock('@/features/workspace/stores/hooks/use-buffer-store', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/workspace/stores/hooks/use-buffer-store')>()),
  useBufferActions: () => ({ openContent }),
}))

describe('NewTabView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    platform.mobile = false
    resetWindowPaneStoreForTests()
    resetEntities()
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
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

  it.each([
    ['desktop', false, ['New Terminal', 'New Browser', 'New File']],
    ['phone', true, ['New Terminal']],
  ])('on the %s offers its actions for a workspace', (_, mobile, names) => {
    platform.mobile = mobile
    render(<NewTabView paneId={ROOT_PANE_ID} wsId="w1" />)
    expect(screen.getAllByRole('button').map((b) => b.textContent)).toEqual(names)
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
      'New Browser',
      undefined,
      () =>
        expect(openContent).toHaveBeenLastCalledWith(expect.objectContaining({ type: 'browser' }), {
          paneId: 'pane-x',
        }),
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
      'New Browser',
      'page-1',
      () =>
        expect(openContent).toHaveBeenLastCalledWith(expect.objectContaining({ type: 'browser' }), {
          paneId: 'pane-x',
          replaceTabId: 'page-1',
        }),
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

  it('draws the phone variant with a larger logo, and the desktop one without', () => {
    const { container, unmount } = render(<NewTabView paneId={ROOT_PANE_ID} wsId="w1" />)
    expect(container.firstElementChild).not.toHaveAttribute('data-variant')
    expect(container.querySelector('svg[aria-hidden="true"]')).not.toHaveAttribute('width')
    unmount()

    platform.mobile = true
    const phone = render(<NewTabView paneId={ROOT_PANE_ID} wsId="w1" />)
    expect(phone.container.firstElementChild).toHaveAttribute('data-variant', 'phone')
    expect(phone.container.querySelector('svg[aria-hidden="true"]')).toHaveAttribute('width', '154')
  })
})
