import type { TerminalSlice } from './slices/terminal-slice'
import type { FileWatcherSlice } from './slices/file-watcher-slice'
import type { RecentFilesSlice } from './slices/recent-files-slice'
import type { FileTreeSlice } from './slices/file-tree-slice'

interface WorkspaceBaseState {
  workspaceId: string
}

export type WorkspaceState = WorkspaceBaseState &
  TerminalSlice &
  FileWatcherSlice &
  RecentFilesSlice &
  FileTreeSlice
