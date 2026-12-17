import { beforeEach, describe, expect, it } from 'vitest'
import { useFileWatcherStore } from '@/features/file-system/controllers/file-watcher-store'

beforeEach(() => useFileWatcherStore.setState({ pendingSaves: new Set() }))

describe('useFileWatcherStore', () => {
  it('tracks and clears pending saves without touching other paths', () => {
    const { markPendingSave, clearPendingSave } = useFileWatcherStore.getState()

    markPendingSave('a.ts')
    markPendingSave('b.ts')
    clearPendingSave('a.ts')

    expect([...useFileWatcherStore.getState().pendingSaves]).toEqual(['b.ts'])
  })

  it('replaces the set on every change so subscribers see it', () => {
    const before = useFileWatcherStore.getState().pendingSaves

    useFileWatcherStore.getState().markPendingSave('a.ts')

    expect(useFileWatcherStore.getState().pendingSaves).not.toBe(before)
  })
})
