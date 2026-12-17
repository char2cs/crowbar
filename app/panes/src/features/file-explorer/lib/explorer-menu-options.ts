import type { EntryKind } from '@/features/file-explorer/lib/entry-kind'

export interface ExplorerMenuOptions {
  workspaceId: string | null
  rootFolderPath?: string
  isLocked?: boolean
  onFileSelect: (path: string, kind: EntryKind) => void | Promise<void>
  onCreateNewFileInDirectory?(
    directoryPath: string,
    fileName: string,
  ): void | string | Promise<string | undefined>
  onGenerateImage?(directoryPath: string): void
  onRefreshDirectory?(path: string): void
  onRenamePath?(path: string, newName?: string): void
  onRevealInFinder?(path: string): void
  onUploadFile?(directoryPath: string): void
  onDuplicatePath?(path: string): void
  onAddFolderToWorkspace?(): void
  onRemoveFolderFromWorkspace?(path: string): void
  isWorkspaceRootPath?(path: string): boolean
  canRemoveWorkspaceRootPath?(path: string): boolean
  onDeleteRequested(candidate: { path: string; isDir: boolean }): void
  onStartInlineEditing: (path: string, kind: EntryKind) => void
  onOpenAllFilesInDirectory(directoryPath: string): Promise<void>
}
