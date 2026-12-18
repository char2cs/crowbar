import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { WorkspaceRetainer } from '@/features/workspace/lib/workspace-retainer'
import {
  destroyWorkspaceStore,
  getActiveWorkspaceId,
  getAllActiveWorkspaceIds,
  setActiveWorkspaceId,
} from '@/features/workspace/stores/registry/workspace-store-registry'
import type { RetentionInputs } from '@/features/workspace/types/retention/retention-inputs'

function inputs(overrides: Partial<RetentionInputs> = {}): RetentionInputs {
  return {
    active: null,
    existing: new Set(),
    paneIds: [],
    viewIds: new Set(),
    ...overrides,
  }
}

afterEach(() => {
  getAllActiveWorkspaceIds().forEach((id) => destroyWorkspaceStore(id))
  setActiveWorkspaceId(null)
})

describe('WorkspaceRetainer', () => {
  it.each([
    ['the active workspace', { active: 'a' }, ['a']],
    ['a workspace with a pane', { active: 'a', paneIds: ['b'] }, ['a', 'b']],
    [
      'a workspace a view chat holds',
      { active: 'a', paneIds: ['b'], viewIds: new Set(['b']) },
      ['a', 'b'],
    ],
  ])('mounts %s', (_name, overrides, expected) => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs(overrides))

    retainer.reconcile()
    expect(retainer.mountedIds()).toEqual(expected)
    expect(getAllActiveWorkspaceIds().sort()).toEqual(expected)
    expect(getActiveWorkspaceId()).toBe('a')
  })

  it('drops a retained workspace that no longer exists and destroys it once told to', () => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs({ active: 'a', paneIds: ['b'], existing: new Set(['a', 'b']) }))
    retainer.reconcile()

    retainer.observe(inputs({ active: 'a', existing: new Set(['a']) }))
    retainer.reconcile()
    expect(retainer.mountedIds()).toEqual(['a'])
    expect(getAllActiveWorkspaceIds().sort()).toEqual(['a', 'b'])

    retainer.destroyPending()
    expect(getAllActiveWorkspaceIds()).toEqual(['a'])
  })

  it('keeps retaining everything while the existing set is still unknown', () => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs({ active: 'a', paneIds: ['b'] }))
    retainer.reconcile()

    retainer.observe(inputs({ active: 'a', paneIds: ['b'] }))
    retainer.reconcile()
    expect(retainer.mountedIds()).toEqual(['a', 'b'])
  })

  it.each([
    ['a retained workspace', 'b', true],
    ['the active workspace', 'a', false],
    ['a workspace that was never retained', 'z', false],
  ])('evictRequested for %s answers %s', (_name, wsId, evicted) => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs({ active: 'a', paneIds: ['b'], viewIds: new Set(['b']) }))
    retainer.reconcile()

    expect(retainer.evictRequested(wsId)).toBe(evicted)
    expect(retainer.isRetained(wsId)).toBe(wsId === 'a' || (wsId === 'b' && !evicted))
  })

  it('does not destroy a pending workspace that was retained again', () => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs({ active: 'a', paneIds: ['b'], viewIds: new Set(['b']) }))
    retainer.reconcile()
    retainer.evictRequested('b')
    retainer.reconcile()

    retainer.destroyPending()

    expect(getAllActiveWorkspaceIds().sort()).toEqual(['a', 'b'])
  })

  it('tears everything down and clears the active workspace', () => {
    const retainer = new WorkspaceRetainer()
    retainer.observe(inputs({ active: 'a', paneIds: ['b'] }))
    retainer.reconcile()

    retainer.teardown()

    expect(getAllActiveWorkspaceIds()).toEqual([])
    expect(getActiveWorkspaceId()).toBeNull()
  })

  it('notifies subscribers on reconcile until they unsubscribe', () => {
    const retainer = new WorkspaceRetainer()
    const listener = vi.fn()
    const unsubscribe = retainer.subscribe(listener)
    retainer.observe(inputs({ active: 'a' }))

    retainer.reconcile()
    unsubscribe()
    retainer.reconcile()

    expect(listener).toHaveBeenCalledTimes(1)
  })
})
