import { create } from 'zustand'
import { createSelectors } from '@/lib/store/zustand-selectors'
import type { FileWatcherState } from './file-watcher-state'

const useFileWatcherStoreBase = create<FileWatcherState>((set, get) => ({
  watchedPaths: [],
  pendingSaves: new Set(),
  markPendingSave: (path) => set({ pendingSaves: new Set([...get().pendingSaves, path]) }),
  clearPendingSave: (path) => {
    const next = new Set(get().pendingSaves)
    next.delete(path)
    set({ pendingSaves: next })
  },
}))

export const useFileWatcherStore = createSelectors(useFileWatcherStoreBase)
