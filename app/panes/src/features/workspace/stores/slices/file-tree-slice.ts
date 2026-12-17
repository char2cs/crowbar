import type { StateCreator } from 'zustand'
import type { AppFile } from '@/features/file-system/types/app-file'
import type { WorkspaceState } from '../workspace-state'

type FileTreeStatus = 'idle' | 'loading' | 'ready' | 'failed'

const IDLE: FileTreeStatus = 'idle'

export interface FileTreeSlice {
  files: AppFile[]
  fileTreeStatus: FileTreeStatus
  fileTreeActions: {
    setFiles(files: AppFile[]): void
    setFileTreeStatus(status: FileTreeStatus): void
  }
}

export function isFileTreeLoading(state: Pick<FileTreeSlice, 'fileTreeStatus'>): boolean {
  return state.fileTreeStatus === IDLE || state.fileTreeStatus === 'loading'
}

export const createFileTreeSlice: StateCreator<
  WorkspaceState,
  [['zustand/immer', never]],
  [],
  FileTreeSlice
> = (set) => ({
  files: [],
  fileTreeStatus: IDLE,
  fileTreeActions: {
    setFiles: (files) => set({ files }),
    setFileTreeStatus: (fileTreeStatus) => set({ fileTreeStatus }),
  },
})
