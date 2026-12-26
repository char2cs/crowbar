import type { StateCreator } from 'zustand'
import type { WorkspaceState } from '../workspace-state'

const MAX_RECENT_FILES = 50

interface RecentFileEntry {
  path: string
  name: string
  lastOpenedAt: number
}

interface RecentFilesActions {
  addRecentFile(path: string, name: string): void
  removeRecentFile(path: string): void
  clearRecentFiles(): void
  getRecentFiles(): RecentFileEntry[]
}

function withoutPath(files: RecentFileEntry[], path: string): RecentFileEntry[] {
  return files.filter((f) => f.path !== path)
}

function withRecentFile(files: RecentFileEntry[], path: string, name: string): RecentFileEntry[] {
  const opened = { path, name, lastOpenedAt: Date.now() }
  return [opened, ...withoutPath(files, path)].slice(0, MAX_RECENT_FILES)
}

export interface RecentFilesSlice {
  recentFiles: RecentFileEntry[]
  recentFilesActions: RecentFilesActions
}

export const createRecentFilesSlice: StateCreator<
  WorkspaceState,
  [['zustand/immer', never]],
  [],
  RecentFilesSlice
> = (set, get) => ({
  recentFiles: [],

  recentFilesActions: {
    addRecentFile: (path, name) =>
      set({ recentFiles: withRecentFile(get().recentFiles, path, name) }),
    removeRecentFile: (path) => set({ recentFiles: withoutPath(get().recentFiles, path) }),
    clearRecentFiles: () => set({ recentFiles: [] }),
    getRecentFiles: () => get().recentFiles,
  },
})
