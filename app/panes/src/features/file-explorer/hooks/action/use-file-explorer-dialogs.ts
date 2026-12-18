import { useCallback, useState } from 'react'
import { readDirectory } from '@/features/file-system/controllers/platform'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import {
  collectLoadedFilesInDirectory,
  collectLocalFilesInDirectory,
  getPathBaseName,
  OPEN_ALL_CONFIRM_THRESHOLD,
} from '@/features/file-explorer/lib/open-all'
import type { FileExplorerDialogs } from '@/features/file-explorer/components/dialog/file-explorer-dialogs'

type OpenHandler = (path: string, isDir: boolean) => void | Promise<void>
type DeleteHandler = (path: string, isDir: boolean) => void
type BusySetter = (busy: boolean) => void
type PathsOpener = (filePaths: string[]) => Promise<void>

interface DeleteCandidate {
  path: string
  isDir: boolean
}

interface OpenAllFilesDialog {
  filePaths: string[]
}

interface UseFileExplorerDialogsOptions {
  workspaceId: string | null
  filteredFiles: FileEntry[]
  isVisible: Parameters<typeof collectLocalFilesInDirectory>[2]
  rootFolderPath?: string
  onFileSelect: OpenHandler
  onFileOpen?: OpenHandler
  onDeletePath?: DeleteHandler
  updateActivePath?: (path: string) => void
}

async function runConfirm(
  setBusy: BusySetter,
  action: () => Promise<unknown>,
  onDone: () => void,
): Promise<void> {
  setBusy(true)
  try {
    await action()
    onDone()
  } finally {
    setBusy(false)
  }
}

async function openSequentially(filePaths: string[], open: OpenHandler): Promise<void> {
  const [filePath, ...rest] = filePaths
  if (filePath === undefined) return
  await Promise.resolve(open(filePath, false))
  await openSequentially(rest, open)
}

async function scanDirectoryFiles(
  scope: Pick<
    UseFileExplorerDialogsOptions,
    'workspaceId' | 'isVisible' | 'filteredFiles' | 'rootFolderPath'
  >,
  directoryPath: string,
): Promise<string[]> {
  const { workspaceId, isVisible, filteredFiles, rootFolderPath } = scope
  try {
    if (!workspaceId) throw new Error('the explorer names no workspace')
    const list = (path: string) => readDirectory(workspaceId, path)
    return await collectLocalFilesInDirectory(directoryPath, list, isVisible)
  } catch (error) {
    console.error('Failed to scan directory for Open All, falling back to loaded tree:', error)
    return collectLoadedFilesInDirectory(filteredFiles, directoryPath, rootFolderPath)
  }
}

async function openOrRequestConfirmation(
  filePaths: string[],
  openPaths: PathsOpener,
  requestConfirmation: (filePaths: string[]) => void,
): Promise<void> {
  const uniqueFilePaths = Array.from(new Set(filePaths))
  if (uniqueFilePaths.length === 0) return
  if (uniqueFilePaths.length > OPEN_ALL_CONFIRM_THRESHOLD) {
    requestConfirmation(uniqueFilePaths)
    return
  }
  await openPaths(uniqueFilePaths)
}

function useOpenAllDialog(options: UseFileExplorerDialogsOptions) {
  const { workspaceId, filteredFiles, isVisible, rootFolderPath } = options
  const { onFileOpen, onFileSelect, updateActivePath } = options
  const [dialog, setDialog] = useState<OpenAllFilesDialog | null>(null)
  const [isOpening, setIsOpening] = useState(false)

  const openPaths = useCallback(
    async (filePaths: string[]) => {
      await openSequentially(filePaths, onFileOpen ?? onFileSelect)
      updateActivePath?.(filePaths[filePaths.length - 1])
    },
    [onFileOpen, onFileSelect, updateActivePath],
  )

  const openAllFilesInDirectory = useCallback(
    async (directoryPath: string) => {
      const filePaths = await scanDirectoryFiles(
        { workspaceId, isVisible, filteredFiles, rootFolderPath },
        directoryPath,
      )
      await openOrRequestConfirmation(filePaths, openPaths, (paths) =>
        setDialog({ filePaths: paths }),
      )
    },
    [filteredFiles, isVisible, openPaths, rootFolderPath, workspaceId],
  )

  const confirm = useCallback(() => {
    if (!dialog) return Promise.resolve()
    return runConfirm(
      setIsOpening,
      () => openPaths(dialog.filePaths),
      () => setDialog(null),
    )
  }, [dialog, openPaths])

  return { dialog, isOpening, setDialog, openAllFilesInDirectory, confirm }
}

function useDeleteDialog(onDeletePath: DeleteHandler | undefined) {
  const [candidate, setCandidate] = useState<DeleteCandidate | null>(null)
  const [isDeleting, setIsDeleting] = useState(false)

  const confirm = useCallback(() => {
    if (!candidate) return Promise.resolve()
    return runConfirm(
      setIsDeleting,
      () => Promise.resolve(onDeletePath?.(candidate.path, candidate.isDir)),
      () => setCandidate(null),
    )
  }, [candidate, onDeletePath])

  return { candidate, isDeleting, setCandidate, confirm }
}

export function useFileExplorerDialogs(options: UseFileExplorerDialogsOptions) {
  const [alertDialog, setAlertDialog] = useState<{ title: string; message: string } | null>(null)
  const openAll = useOpenAllDialog(options)
  const remove = useDeleteDialog(options.onDeletePath)

  const showAlertDialog = useCallback((title: string, message: string) => {
    setAlertDialog({ title, message })
  }, [])

  const dialogProps: Parameters<typeof FileExplorerDialogs>[0] = {
    alertDialog,
    onCloseAlertDialog: () => setAlertDialog(null),
    openAllFilesDialog: openAll.dialog,
    isOpeningAllFiles: openAll.isOpening,
    onCloseOpenAllFilesDialog: () => openAll.setDialog(null),
    onConfirmOpenAllFiles: () => void openAll.confirm(),
    deleteCandidate: remove.candidate,
    isDeletingPath: remove.isDeleting,
    onCloseDeleteDialog: () => remove.setCandidate(null),
    onConfirmDelete: () => void remove.confirm(),
    getPathBaseName,
  }

  return {
    showAlertDialog,
    requestDelete: remove.setCandidate,
    openAllFilesInDirectory: openAll.openAllFilesInDirectory,
    dialogProps,
  }
}
