import type { FolderMark } from './folder-mark'

export interface ViewedToggle {
  mark(marks: readonly FolderMark[]): void
  unmark(marks: readonly FolderMark[]): void
}
