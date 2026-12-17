type IsDirectory = boolean

export interface ExplorerMenuOptions {
  workspaceId: string | null
  rootFolderPath?: string
  isLocked?: boolean
  onFileSelect(path: string, isDir: IsDirectory): void | Promise<void>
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
  onStartInlineEditing(path: string, isFolder: IsDirectory): void
  onOpenAllFilesInDirectory(directoryPath: string): Promise<void>
}
