import { beforeEach, describe, expect, it, vi } from 'vitest'
import { runRowIntent, treeLocks } from '@/features/window/row-commands/row-intents'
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
  openThread: async () => {},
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
