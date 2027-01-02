import { act, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { ExtensionDialog } from '@/features/extension-page/dialog/extension-dialog'
import type { DialogRequest } from '@/features/extension-page/dialog/dialog-request'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { resetEntities, seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import {
  daemonAnswer,
  gitExtension,
  pageOf,
} from '@/__tests__/__fixtures__/extension-page/git-extension'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

const fetched = vi.fn<typeof fetch>()

const request: DialogRequest = {
  id: 'd1',
  hostId: 'local',
  spaceId: 's1',
  extensionId: 'git',
  extensionName: 'Git',
  modal: {
    id: 'discard',
    title: 'Discard worktree',
    entry: 'ui/index.html#discard',
    size: 'small',
  },
  params: { folder: 'f1' },
  row: { rowId: 't1', folderId: 'f1' },
  onClose: 'git.discard-done',
  holds: true,
  failed: 'Couldn’t Discard feature',
}

const removals = () => Object.values(useLocalOperationsStore.getState().ops)
const bodies = () =>
  fetched.mock.calls.map(([, init]) => JSON.parse(init!.body as string) as object)
const frame = () => screen.getByTitle<HTMLIFrameElement>('Discard worktree')

function open(over: Partial<DialogRequest> = {}) {
  render(<ExtensionDialog />)
  act(() => useExtensionDialogStore.getState().open({ ...request, ...over }))
  const page = pageOf(frame())
  page.say({ kind: 'pane.register', typeId: 'ext.git.discard' })
  return page
}

beforeEach(() => {
  useExtensionDialogStore.setState({ dialog: null })
  useLocalOperationsStore.setState({ ops: {} })
  extensionStore.setState(extensionStore.getInitialState(), true)
  extensionStore.getState().keepContributions('local', [gitExtension()])
  fetched.mockReset()
  fetched.mockImplementation(() => daemonAnswer(200, { success: true, data: {} }))
  vi.stubGlobal('fetch', fetched)
})
afterEach(() => vi.unstubAllGlobals())

describe('ExtensionDialog', () => {
  it('frames the declared modal under a header the app draws, and hands it its params', () => {
    const page = open()

    expect(frame().getAttribute('src')).toContain('/v1/ext/git/ui/index.html?t=ext.git.discard')
    expect(frame().getAttribute('src')).toContain('#discard')
    expect(frame().getAttribute('sandbox')).toBe('allow-scripts')
    expect(screen.getByText('Git · Local')).toBeInTheDocument()
    expect(page.of('lifecycle')[0]).toMatchObject({ event: 'mount', params: { folder: 'f1' } })
  })

  it('opens its extension’s tab in the thread on screen', () => {
    resetEntities()
    resetWindowPaneStoreForTests()
    seedHomeTree('p1', { chats: [{ id: 't9', repoId: '', title: 't9', order: 0 }] })
    windowPaneStore.getState().paneActions.openChat('t9', { projectId: 'p1', workspaceId: 'w1' })
    const page = open()
    page.say({ kind: 'pane.open', typeId: 'ext.git.review', params: {} })
    expect(windowPaneStore.getState().buffers).toEqual([
      expect.objectContaining({ tabId: 'review', params: { threadId: 't9' } }),
    ])
  })

  it('asks as the page from the row’s folder, however its params name it', async () => {
    open({ params: { folder: 'repo:/w' } }).say({
      kind: 'request',
      id: 1,
      method: 'git.work-at-risk',
    })

    await waitFor(() => expect(fetched).toHaveBeenCalled())
    expect(bodies()[0]).toMatchObject({ origin: 'page', spaceId: 's1', folderId: 'f1' })
  })

  it('takes the page’s title and shows that it is busy', () => {
    const page = open()

    page.say({ kind: 'modal.setTitle', title: 'Discard feature?' })
    page.say({ kind: 'modal.setBusy', busy: true })
    expect(screen.getByRole('heading', { name: 'Discard feature?' })).toBeInTheDocument()
    expect(screen.getByRole('status', { name: 'Working' })).toBeInTheDocument()

    page.say({ kind: 'modal.setBusy', busy: false })
    expect(screen.queryByRole('status', { name: 'Working' })).toBeNull()
  })

  it('grows to the height its page asks for', () => {
    open().say({ kind: 'pane.setHeight', height: 420 })

    expect(frame().parentElement).toHaveStyle({ height: '420px' })
  })

  it('posts the on-close action once for a result and hides the row at once', async () => {
    const page = open()
    const result = { value: { confirmed: true }, consent: 'discard-work-at-risk' }

    page.say({ kind: 'modal.close', result })
    page.say({ kind: 'modal.close', result })

    expect(screen.queryByTitle('Discard worktree')).toBeNull()
    expect(removals()).toEqual([
      expect.objectContaining({ kind: 'row.hold', folderId: 'f1', threadId: 't1' }),
    ])
    expect(bodies()).toEqual([
      {
        id: 'git.discard-done',
        origin: 'user',
        values: { confirmed: true },
        consent: 'discard-work-at-risk',
        resumeConsent: 'discard-work-at-risk',
        spaceId: 's1',
        folderId: 'f1',
        threadId: 't1',
      },
    ])
    const headers = fetched.mock.calls[0][1]!.headers as Record<string, string>
    expect(headers['Idempotency-Key']).toBeTruthy()
  })

  it.each([
    [{}, 'keep-work-at-risk', 'keep-work-at-risk'],
    [
      { consent: 'discard-work-at-risk', 'resume-consent': 'keep-work-at-risk' },
      'discard-work-at-risk',
      'keep-work-at-risk',
    ],
  ])('keeps work at risk unless the result %o says so', (result, consent, resumeConsent) => {
    open().say({ kind: 'modal.close', result })

    expect(bodies()[0]).toMatchObject({ consent, resumeConsent })
  })

  it.each([
    ['without a result', undefined, {}],
    ['with no on-close declared', { value: {} }, { onClose: null }],
  ])('posts nothing and hides nothing %s', (_, result, over) => {
    open(over).say({ kind: 'modal.close', result })

    expect(screen.queryByTitle('Discard worktree')).toBeNull()
    expect(fetched).not.toHaveBeenCalled()
    expect(removals()).toEqual([])
  })

  it.each([
    ['a consent it does not know', { consent: 'destroy-everything' }],
    ['a result that is no object', 'yes'],
  ])('refuses %s and stays open', (_, result) => {
    const page = open()

    page.say({ kind: 'modal.close', result })

    expect(page.of('protocol.error')).toHaveLength(1)
    expect(frame()).toBeInTheDocument()
    expect(fetched).not.toHaveBeenCalled()
  })

  it('brings the row back and says why when the daemon refuses', async () => {
    const toasts = watchToasts()
    fetched.mockImplementation(() =>
      daemonAnswer(409, { success: false, error: 'the checkout is locked', code: 'conflict' }),
    )

    open().say({ kind: 'modal.close', result: { value: {} } })

    await waitFor(() =>
      expectReported(toasts, 'Couldn’t Discard feature', 'the checkout is locked'),
    )
    expect(removals()).toEqual([])
  })

  const press = () => act(() => screen.getByRole('button', { name: 'Close' }).click())

  it('closes at once when the page does not ask to be asked', () => {
    open()

    press()

    expect(screen.queryByTitle('Discard worktree')).toBeNull()
    expect(fetched).not.toHaveBeenCalled()
  })

  it.each([
    [true, false],
    [false, true],
  ])('asks a page that handles dismissal, whose answer %s decides', (close, stays) => {
    const page = open()
    page.say({ kind: 'modal.onDismissRequest' })

    press()
    expect(page.of('modal.dismissRequest')).toHaveLength(1)
    expect(frame()).toBeInTheDocument()
    page.say({ kind: 'modal.dismissAnswer', close })

    expect(screen.queryByTitle('Discard worktree') !== null).toBe(stays)
  })

  it('closes on the second press whatever the page did with the first', () => {
    const page = open()
    page.say({ kind: 'modal.onDismissRequest' })

    press()
    press()

    expect(screen.queryByTitle('Discard worktree')).toBeNull()
  })

  it('closes when its extension is switched off', () => {
    open()

    act(() => extensionStore.getState().keepContributions('local', []))

    expect(useExtensionDialogStore.getState().dialog).toBeNull()
  })
})
