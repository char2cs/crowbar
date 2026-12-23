export interface FileWatcherState {
  watchedPaths: string[]
  pendingSaves: Set<string>
  markPendingSave(path: string): void
  clearPendingSave(path: string): void
}
