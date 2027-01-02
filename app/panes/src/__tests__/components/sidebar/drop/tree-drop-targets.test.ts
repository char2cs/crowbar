import { beforeEach, describe, expect, it } from 'vitest'
import { dropSlot, treeDropTargets } from '@/components/sidebar/drop/tree-drop-targets'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { ALL_MODES, NO_MODES } from '@/components/tree-dnd/policy/drop-core'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'

const row = (id: string, over: Partial<SidebarRow> = {}): SidebarRow => ({
  id,
  kind: 'chat',
  parentId: null,
  order: 0,
  label: id,
  workspaceId: id,
  working: false,
  hasView: false,
  ...over,
})

const rows = [
  row('f', { kind: 'folder' }),
  row('a', { parentId: 'f' }),
  row('b', { parentId: 'f', order: 1 }),
  row('g', { kind: 'folder', order: 1 }),
  row('c', { order: 2 }),
]

type TreeLocks = Parameters<typeof treeDropTargets>[2]

const free: TreeLocks = {
  busy: new Set(),
  off: new Set(),
  frozen: new Set(),
  threadless: new Set(),
  folderless: new Set(),
}

const modes = (subject: string, target: string, locks: Partial<TreeLocks> = {}) =>
  treeDropTargets(rows, subject, { ...free, ...locks })!.targets[target]!.modes

beforeEach(() => resetOperations())

describe('treeDropTargets', () => {
  it.each(['a', 'f'])('lets %s go around and into another row', (subject) => {
    expect(modes(subject, 'c')).toEqual(ALL_MODES)
    expect(modes(subject, 'g')).toEqual(ALL_MODES)
  })

  it('keeps a row off itself and out of its own insides', () => {
    expect(modes('f', 'f')).toEqual(NO_MODES)
    expect(modes('f', 'b')).toEqual(NO_MODES)
  })

  it('moves nothing that is busy, and drops on nothing busy', () => {
    expect(modes('a', 'c', { busy: new Set(['a']) })).toEqual(NO_MODES)
    expect(modes('a', 'c', { busy: new Set(['c']) })).toEqual(NO_MODES)
  })

  it('lets a running thread be moved, which the daemon holds until the turn ends', () => {
    const working = rows.map((r) => (r.id === 'a' ? { ...r, working: true } : r))
    expect(treeDropTargets(working, 'a', free)!.targets.c!.modes).toEqual(ALL_MODES)
  })

  it('takes no drop into a switched-off folder and lets a thread leave it', () => {
    const off = new Set(['f', 'a', 'b'])
    const frozen = new Set(['f'])
    expect(modes('c', 'f', { off, frozen })).toEqual({ before: true, after: true, into: false })
    expect(modes('c', 'b', { off, frozen })).toEqual(NO_MODES)
    expect(modes('a', 'c', { off, frozen })).toEqual(ALL_MODES)
    expect(modes('f', 'c', { off, frozen })).toEqual(NO_MODES)
  })

  it('answers nothing for a row that is not there', () => {
    expect(treeDropTargets(rows, 'ghost', free)).toBeNull()
  })
})

describe('dropSlot', () => {
  it.each([
    ['into a folder, at its end', 'c', 'f', 'into', { parentId: 'f', index: 2 }],
    ['before a sibling, counted without itself', 'a', 'b', 'before', { parentId: 'f', index: 0 }],
    ['after a sibling', 'a', 'b', 'after', { parentId: 'f', index: 1 }],
    ['out to the root', 'a', 'g', 'before', { parentId: null, index: 1 }],
  ] as const)('places %s', (_, subject, target, mode, slot) => {
    expect(dropSlot(rows, { subjectId: subject, targetId: target, mode })).toMatchObject(slot)
  })

  it('names the siblings in their new order', () => {
    const slot = dropSlot(rows, { subjectId: 'c', targetId: 'b', mode: 'before' })
    expect(slot!.siblings).toEqual(['a', 'c', 'b'])
  })
})
