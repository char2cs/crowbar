import type { FolderMark } from '@/changes/tree/node/folder-mark'

export interface ViewedToggle {
  mark(marks: readonly FolderMark[]): void
  unmark(marks: readonly FolderMark[]): void
}
