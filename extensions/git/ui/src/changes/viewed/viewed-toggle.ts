import type { FolderMark } from '@/changes/tree/model/folder-mark'

export interface ViewedToggle {
  mark(marks: readonly FolderMark[]): void
  unmark(marks: readonly FolderMark[]): void
}
