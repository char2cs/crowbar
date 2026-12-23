import { beforeEach, describe, expect, it, vi } from 'vitest'
import { runRowIntent, treeLocks } from '@/features/window/row-commands/row-intents'
import { git, pushed } from '@/__tests__/__fixtures__/entities/git-extension'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { expectReported, watchToasts } from '@/__tests__/__fixtures__/daemon/reports'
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
