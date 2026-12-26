import { describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/persistence/layout/workspace-layout', () => ({
  saveWorkspaceLayout: vi.fn().mockResolvedValue(undefined),
}))

import { WorkspaceRegistry } from '@/features/workspace/stores/registry/workspace-registry'

describe('WorkspaceRegistry', () => {
  it.each([
    ['the same store for the same id', 'a', 'a', true],
    ['different stores for different ids', 'a', 'b', false],
  ])('getOrCreate hands out %s', (_name, first, second, same) => {
    const registry = new WorkspaceRegistry()
    expect(registry.getOrCreate(first) === registry.getOrCreate(second)).toBe(same)
  })

  it('reports registered and destroyed changes to subscribers until they stop', () => {
    const registry = new WorkspaceRegistry()
    const changes: string[] = []
    const stop = registry.subscribe((change) => changes.push(change))

    registry.getOrCreate('a')
    registry.getOrCreate('a')
    registry.destroy('a')
    stop()
    registry.getOrCreate('b')

    expect(changes).toEqual(['registered', 'destroyed'])
  })

  it('forgets a destroyed store', () => {
    const registry = new WorkspaceRegistry()
    registry.getOrCreate('a')
    registry.destroy('a')
    expect(registry.get('a')).toBeUndefined()
    expect(registry.ids()).toEqual([])
  })

  it('tells active-id subscribers only when the id changes', () => {
    const registry = new WorkspaceRegistry()
    const listener = vi.fn()
    const stop = registry.subscribeActiveId(listener)

    registry.setActiveId('a')
    registry.setActiveId('a')
    registry.setActiveId(null)
    stop()
    registry.setActiveId('b')

    expect(listener).toHaveBeenCalledTimes(2)
    expect(registry.getActiveId()).toBe('b')
  })

  it('keeps one detached store for ids with no registered store', () => {
    const registry = new WorkspaceRegistry()
    expect(registry.detachedStore()).toBe(registry.detachedStore())
    expect(registry.ids()).toEqual([])
  })
})
