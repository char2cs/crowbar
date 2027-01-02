import { beforeEach, describe, expect, it, vi } from 'vitest'
import { runRowIntent, treeLocks } from '@/features/window/row-commands/row-intents'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { expectReported, refusal, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'
import type { RowFacts } from '@/features/window/space-rows/row-facts'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'

const daemon = vi.hoisted(() => ({ apiFetch: vi.fn(async () => ({})) }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: daemon.apiFetch }))

const row = (id: string, kind: SidebarRow['kind'] = 'chat'): SidebarRow => ({
  id,
  kind,
  parentId: null,
  order: 0,
  label: id,
  workspaceId: null,
  working: false,
  hasView: false,
})

const facts = (over: Partial<RowFacts> = {}): RowFacts => ({
  owner: null,
  ownerOff: false,
  ready: true,
  failed: false,
  locked: false,
  decorations: [],
  ...over,
})

const rows = [row('plain'), row('off', 'folder'), row('owned'), row('making')]
const known = new Map([
  ['plain', facts({ ownerOff: true })],
  ['off', facts({ ownerOff: true })],
  ['owned', facts({ ownerOff: true, owner: 'git' })],
  ['making', facts({ ready: false })],
])

const item = (id: string) => ({
  id,
  title: id,
  icon: '',
  destructive: false,
  enabled: true,
  confirm: null,
})

const offered = item('cancel-move')

const context = (offered: ReturnType<typeof item>) => ({
  rows,
  facts: known,
  space: { id: 's1', hostId: 'local' },
  menus: { plain: [offered] },
  contributions: [],
  running: new Map(),
  openDraft: () => {},
  closeList: () => {},
})

beforeEach(() => daemon.apiFetch.mockClear())

describe('treeLocks', () => {
  it('holds a switched-off folder in place and leaves a thread inside it free', () => {
    const locks = treeLocks({ rows, facts: known })
    expect([...locks.off]).toEqual(['plain', 'off', 'owned'])
    expect([...locks.frozen]).toEqual(['off', 'owned'])
    expect([...locks.busy]).toEqual(['making'])
  })
})

describe('runRowIntent', () => {
  it.each([
    ['an item the row offers', offered, 'cancel-move', 1],
    ['a disabled item', { ...offered, enabled: false }, 'cancel-move', 0],
    ['an item the row does not offer', offered, 'remove', 0],
  ])('runs %s', (_, shown, actionId, calls) => {
    runRowIntent(context(shown), { type: 'rowAction', rowId: 'plain', actionId })
    expect(daemon.apiFetch).toHaveBeenCalledTimes(calls)
  })
})

describe('an item that opens a new thread', () => {
  const held = facts({
    owner: 'git',
    folder: folderRecord({ id: 'w', owner: 'git', path: '/w' }),
    decorations: pushed([{ id: 'git.import' }]),
  })

  const run = (mode: string) => {
    const spies = { openDraft: vi.fn(), closeList: vi.fn() }
    const actions = git.actions.map((action) =>
      action.id === 'git.import'
        ? { ...action, opens: { ...action.opens!, newThread: { mode } } }
        : action,
    )
    const shown = {
      ...context(item('git.import')),
      ...spies,
      rows: [row('w', 'folder')],
      facts: new Map([['w', held]]),
      menus: { w: [item('git.import')] },
      contributions: [{ ...git, actions }],
    }
    runRowIntent(shown, { type: 'rowAction', rowId: 'w', actionId: 'git.import' })
    return spies
  }

  it('closes the list and drafts in the row’s folder and Space, sending nothing', () => {
    const { openDraft, closeList } = run('import')

    expect(closeList).toHaveBeenCalledOnce()
    expect(openDraft).toHaveBeenCalledExactlyOnceWith({
      spaceId: 's1',
      folderId: 'w',
      parentThreadId: '',
      mode: 'import',
    })
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })

  it('refuses a mode it does not know with a toast', () => {
    const toasts = watchToasts()
    const { openDraft, closeList } = run('clone')

    expect(openDraft).not.toHaveBeenCalled()
    expect(closeList).not.toHaveBeenCalled()
    expectReported(toasts, 'Couldn’t Import w', 'the new-thread mode "clone" is not known')
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })
})

describe('an item that opens a dialog', () => {
  const decorations = pushed([{ id: 'git.remove' }])
  const held = facts({
    owner: 'git',
    folder: folderRecord({ id: 'w', owner: 'git', ownerKey: 'repo:/w', path: '/w' }),
    decorations,
  })
  const declared = { id: 'remove-repo', title: 'Delete repository', entry: 'ui/x', size: 'small' }

  const run = (modals: (typeof git)['modals']) => {
    const closeList = vi.fn()
    const shown = {
      ...context(item('git.remove')),
      closeList,
      rows: [row('w', 'folder')],
      facts: new Map([['w', held]]),
      menus: { w: [item('git.remove')] },
      contributions: [{ ...git, modals }],
    }
    runRowIntent(shown, { type: 'rowAction', rowId: 'w', actionId: 'git.remove' })
    return closeList
  }

  beforeEach(() => useExtensionDialogStore.setState({ dialog: null }))

  it('closes the list and opens it on the row’s folder, sending nothing itself', () => {
    const closeList = run([{ ...declared, params: ['folder'] }])

    expect(closeList).toHaveBeenCalledOnce()
    expect(useExtensionDialogStore.getState().dialog).toMatchObject({
      hostId: 'local',
      spaceId: 's1',
      extensionId: 'git',
      extensionName: 'Git',
      modal: declared,
      params: { folder: 'w' },
      row: { rowId: 'w', folderId: 'w' },
      onClose: 'git.remove-done',
      holds: true,
      failed: 'Couldn’t Delete Repo w',
    })
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })

  it('closes the list over a dialog already up and leaves that one', () => {
    const busy = { id: 'other' } as never
    useExtensionDialogStore.setState({ dialog: busy })

    const closeList = run([{ ...declared, params: ['folder'] }])

    expect(closeList).toHaveBeenCalledOnce()
    expect(useExtensionDialogStore.getState().dialog).toBe(busy)
  })

  it.each([
    ['a modal the extension does not declare', [], 'the modal "remove-repo" is not declared'],
    [
      'a param the row cannot give',
      [{ ...declared, params: ['branch'] }],
      'the modal parameter "branch" is not known',
    ],
  ])('refuses %s with a toast', (_, modals, reason) => {
    const toasts = watchToasts()

    run(modals)

    expectReported(toasts, 'Couldn’t Delete Repo w', reason)
    expect(useExtensionDialogStore.getState().dialog).toBeNull()
    expect(daemon.apiFetch).not.toHaveBeenCalled()
  })
  it('names the folder by its id to an extension that does not own it', () => {
    const unowned = facts({
      folder: folderRecord({ id: 'w' }),
      decorations: pushed([{ id: 'git.remove' }]),
    })
    const shown = {
      ...context(item('git.remove')),
      rows: [row('w', 'folder')],
      facts: new Map([['w', unowned]]),
      menus: { w: [item('git.remove')] },
      contributions: [{ ...git, modals: [{ ...declared, params: ['folder'] }] }],
    }

    runRowIntent(shown, { type: 'rowAction', rowId: 'w', actionId: 'git.remove' })

    expect(useExtensionDialogStore.getState().dialog?.params).toEqual({ folder: 'w' })
  })

  it('says why when a refused discard finds another dialog already up', async () => {
    const toasts = watchToasts()
    const risky = facts({
      owner: 'git',
      folder: folderRecord({ id: 'w', owner: 'git', path: '/w' }),
      decorations: pushed([{ id: 'git.discard' }]),
    })
    const busy = { id: 'other' } as never
    useExtensionDialogStore.setState({ dialog: busy })
    daemon.apiFetch.mockRejectedValueOnce(
      refusal('git.discard on folder w of git: work-at-risk 2 uncommitted files', 'forbidden'),
    )
    const shown = {
      ...context(item('git.discard')),
      rows: [row('w', 'folder')],
      facts: new Map([['w', risky]]),
      menus: { w: [item('git.discard')] },
      contributions: [git],
    }

    runRowIntent(shown, { type: 'rowAction', rowId: 'w', actionId: 'git.discard' })

    await vi.waitFor(() =>
      expectReported(
        toasts,
        'Couldn’t Discard w',
        'git.discard on folder w of git: work-at-risk 2 uncommitted files',
      ),
    )
    expect(useExtensionDialogStore.getState().dialog).toBe(busy)
  })
})
