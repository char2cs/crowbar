import { describe, expect, it, vi } from 'vitest'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'
import { StashRegistry } from '@/features/agent/composer/draft/stash/stash-registry'

const item = (id: string): PromptStash => ({
  id,
  markdown: id,
  createdAt: '2026-01-02T03:04:05.000Z',
})

describe('StashRegistry', () => {
  it('notifies listeners until they unsubscribe', () => {
    const registry = new StashRegistry()
    const listener = vi.fn()
    const unsubscribe = registry.subscribe(listener)

    registry.notify()
    unsubscribe()
    registry.notify()

    expect(listener).toHaveBeenCalledTimes(1)
  })

  it('reloads a snapshot only when the raw value changes', () => {
    const registry = new StashRegistry()
    const load = vi.fn(() => [item('a')])

    const first = registry.snapshot('k', 'raw', load)
    expect(registry.snapshot('k', 'raw', load)).toBe(first)
    expect(load).toHaveBeenCalledTimes(1)
    expect(registry.snapshot('k', 'other', load)).not.toBe(first)
    expect(load).toHaveBeenCalledTimes(2)
  })
})
