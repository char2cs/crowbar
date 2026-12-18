import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { usePaneNewTabActions } from '@/features/tabs/hooks/tab/use-pane-new-tab-actions'
import * as openDocumentModule from '@/features/editor/documents/open/open-document'

const ensurePaneChatThenOpen = vi.hoisted(() => vi.fn())
const openNewTabPage = vi.hoisted(() => vi.fn())
const openContent = vi.hoisted(() => vi.fn())

vi.mock('@/features/panes/lib/action/pane-command-actions', () => ({
  ensurePaneChatThenOpen,
  openNewTabPage,
}))
vi.mock('@/features/workspace/stores/hooks/use-buffer-store', () => ({
  useBufferActions: () => ({ openContent }),
}))

const openUntitled = vi.spyOn(openDocumentModule, 'openUntitledDocument').mockResolvedValue('')

type Actions = ReturnType<typeof usePaneNewTabActions>

beforeEach(() => {
  vi.clearAllMocks()
  ensurePaneChatThenOpen.mockImplementation(
    (ws: string, _pane: string, open: (target: string, tabWs: string) => void) =>
      open('pane-x', ws),
  )
})

describe('usePaneNewTabActions', () => {
  it.each<[string, (a: Actions) => () => void]>([
    ['a terminal', (a) => a.onNewTerminal],
    ['a browser', (a) => a.onNewBrowser],
    ['a file', (a) => a.onNewFile],
  ])('opens nothing for %s without a workspace', (_, pick) => {
    const { result } = renderHook(() => usePaneNewTabActions(null, 'pane-1'))
    pick(result.current)()
    expect(ensurePaneChatThenOpen).not.toHaveBeenCalled()
    expect(openContent).not.toHaveBeenCalled()
    expect(openUntitled).not.toHaveBeenCalled()
  })

  it.each([
    ['into a new tab', undefined, { paneId: 'pane-x' }],
    ['over the New Tab page', 'page-1', { paneId: 'pane-x', replaceTabId: 'page-1' }],
  ])('opens a terminal %s through the pane-chat guard', (_, replaceTabId, placement) => {
    const { result } = renderHook(() => usePaneNewTabActions('w1', 'pane-1', replaceTabId))
    result.current.onNewTerminal()
    expect(ensurePaneChatThenOpen).toHaveBeenCalledWith('w1', 'pane-1', expect.any(Function))
    expect(openContent).toHaveBeenCalledWith({ type: 'terminal', workspaceId: 'w1' }, placement)
  })

  it.each([
    ['into a new tab', undefined, { paneId: 'pane-x' }],
    ['over the New Tab page', 'page-1', { paneId: 'pane-x', replaceTabId: 'page-1' }],
  ])('opens a browser %s through the pane-chat guard', (_, replaceTabId, placement) => {
    const { result } = renderHook(() => usePaneNewTabActions('w1', 'pane-1', replaceTabId))
    result.current.onNewBrowser()
    expect(openContent).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'browser', workspaceId: 'w1' }),
      placement,
    )
  })

  it.each([
    ['into a new tab', undefined],
    ['over the New Tab page', 'page-1'],
  ])('opens an untitled file %s through the pane-chat guard', (_, replaceTabId) => {
    const { result } = renderHook(() => usePaneNewTabActions('w1', 'pane-1', replaceTabId))
    result.current.onNewFile()
    expect(openUntitled).toHaveBeenCalledWith('w1', 'pane-x', replaceTabId)
  })

  it('opens a New Tab page in the pane', () => {
    const { result } = renderHook(() => usePaneNewTabActions('w1', 'pane-1'))
    result.current.onNewTab()
    expect(openNewTabPage).toHaveBeenCalledWith('w1', 'pane-1')
  })
})
