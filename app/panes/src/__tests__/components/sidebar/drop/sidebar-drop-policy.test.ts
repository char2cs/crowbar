import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { SIDEBAR_DROP_POLICY } from '@/components/sidebar/drop/sidebar-drop-policy'
import { ALL_MODES, EDGE_BAND_HEAVY, NO_MODES } from '@/components/tree-dnd/policy/drop-core'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'
import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import { runOperation } from '@/core/entities/operation/run-operation'
import { type OperationReply } from '@/core/entities/operation/operation-reply'

function row(over: Partial<SidebarRow> & { id: string }): SidebarRow {
  return {
    kind: 'chat',
    parentId: null,
    order: 0,
    label: over.id,
    workspaceId: 'ws-1',
    working: false,
    hasView: false,
    ...over,
  }
}

beforeEach(() => resetOperations())
afterEach(() => resetOperations())

describe('SIDEBAR_DROP_POLICY', () => {
  it.each([
    ['no subjects', [], row({ id: 't' }), NO_MODES],
    ['a chat onto another chat', [row({ id: 'a' })], row({ id: 't' }), ALL_MODES],
    ['a chat onto itself', [row({ id: 'a' })], row({ id: 'a' }), NO_MODES],
    ['a working chat', [row({ id: 'a', working: true })], row({ id: 't' }), NO_MODES],
    ['a non-chat subject', [row({ id: 'a', kind: 'folder' })], row({ id: 't' }), NO_MODES],
  ])('allows %s as expected', (_, subjects, target, expected) => {
    expect(SIDEBAR_DROP_POLICY.allowedModes(subjects, target)).toEqual(expected)
  })

  it('refuses a second drop while the subject workspace has a running operation', () => {
    const reply: OperationReply = { items: [] }
    runOperation(
      {
        kind: 'workspace.reparent',
        subject: { kind: 'workspace', id: 'ws-1' },
        projectId: 'p1',
        label: 'Move',
      },
      () => new Promise<OperationReply>(() => reply),
    )
    expect(SIDEBAR_DROP_POLICY.allowedModes([row({ id: 'a' })], row({ id: 't' }))).toEqual(NO_MODES)
  })

  it('uses the heavy edge band for every kind', () => {
    expect(SIDEBAR_DROP_POLICY.edgeBandFor('chat')).toBe(EDGE_BAND_HEAVY)
    expect(SIDEBAR_DROP_POLICY.edgeBandFor('folder')).toBe(EDGE_BAND_HEAVY)
  })
})
