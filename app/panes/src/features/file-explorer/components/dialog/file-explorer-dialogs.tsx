import { Warning as AlertTriangle } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { AppDialog as Dialog } from '@/components/ui/dialog-host/app-dialog'

interface AlertDialogState {
  title: string
  message: string
}

interface OpenAllFilesDialogState {
  filePaths: string[]
}

interface DeleteCandidateState {
  path: string
  isDir: boolean
}

const MESSAGE_CLASS = 'text-foreground text-sm'
const DISABLED_CLASS = 'disabled:cursor-not-allowed disabled:opacity-50'

interface FileExplorerDialogsProps {
  alertDialog: AlertDialogState | null
  onCloseAlertDialog: () => void
  openAllFilesDialog: OpenAllFilesDialogState | null
  isOpeningAllFiles: boolean
  onCloseOpenAllFilesDialog: () => void
  onConfirmOpenAllFiles: () => void
  deleteCandidate: DeleteCandidateState | null
  isDeletingPath: boolean
  onCloseDeleteDialog: () => void
  onConfirmDelete: () => void
  getPathBaseName: (path: string) => string
}

type AlertProps = Pick<FileExplorerDialogsProps, 'alertDialog' | 'onCloseAlertDialog'>
type OpenAllProps = Pick<
  FileExplorerDialogsProps,
  'openAllFilesDialog' | 'isOpeningAllFiles' | 'onCloseOpenAllFilesDialog' | 'onConfirmOpenAllFiles'
>
type DeleteProps = Pick<
  FileExplorerDialogsProps,
  | 'deleteCandidate'
  | 'isDeletingPath'
  | 'onCloseDeleteDialog'
  | 'onConfirmDelete'
  | 'getPathBaseName'
>

function deleteMessage(candidate: DeleteCandidateState, baseName: string): string {
  if (candidate.isDir) {
    return `Are you sure you want to delete the folder "${baseName}" and all its contents? This action cannot be undone.`
  }
  return `Are you sure you want to delete the file "${baseName}"? This action cannot be undone.`
}

function AlertDialogView({ alertDialog, onCloseAlertDialog }: AlertProps) {
  if (!alertDialog) return null
  return (
    <Dialog
      title={alertDialog.title}
      icon={AlertTriangle}
      onClose={onCloseAlertDialog}
      footer={
        <Button onClick={onCloseAlertDialog} variant="ghost" compact>
          OK
        </Button>
      }
    >
      <p className={MESSAGE_CLASS}>{alertDialog.message}</p>
    </Dialog>
  )
}

function OpenAllFilesDialogView({
  openAllFilesDialog,
  isOpeningAllFiles,
  onCloseOpenAllFilesDialog,
  onConfirmOpenAllFiles,
}: OpenAllProps) {
  if (!openAllFilesDialog) return null
  return (
    <Dialog
      title="Open All Files"
      icon={AlertTriangle}
      onClose={() => (isOpeningAllFiles ? undefined : onCloseOpenAllFilesDialog())}
      footer={
        <>
          <Button
            onClick={onCloseOpenAllFilesDialog}
            disabled={isOpeningAllFiles}
            variant="default"
          >
            Cancel
          </Button>
          <Button onClick={onConfirmOpenAllFiles} disabled={isOpeningAllFiles} variant="secondary">
            {isOpeningAllFiles ? 'Opening...' : 'Open'}
          </Button>
        </>
      }
    >
      <p className={MESSAGE_CLASS}>
        {openAllFilesDialog.filePaths.length} files will be opened in tabs. Continue?
      </p>
    </Dialog>
  )
}

function DeleteDialogView({
  deleteCandidate,
  isDeletingPath,
  onCloseDeleteDialog,
  onConfirmDelete,
  getPathBaseName,
}: DeleteProps) {
  if (!deleteCandidate) return null
  return (
    <Dialog
      title={deleteCandidate.isDir ? 'Delete Folder' : 'Delete File'}
      icon={AlertTriangle}
      onClose={() => (isDeletingPath ? undefined : onCloseDeleteDialog())}
      footer={
        <>
          <Button
            onClick={onCloseDeleteDialog}
            disabled={isDeletingPath}
            variant="default"
            className={DISABLED_CLASS}
          >
            Cancel
          </Button>
          <Button
            onClick={onConfirmDelete}
            disabled={isDeletingPath}
            variant="destructive"
            className={DISABLED_CLASS}
          >
            {isDeletingPath ? 'Deleting...' : 'Delete'}
          </Button>
        </>
      }
    >
      <p className={MESSAGE_CLASS}>
        {deleteMessage(deleteCandidate, getPathBaseName(deleteCandidate.path))}
      </p>
    </Dialog>
  )
}

export function FileExplorerDialogs(props: FileExplorerDialogsProps) {
  return (
    <>
      <AlertDialogView {...props} />
      <OpenAllFilesDialogView {...props} />
      <DeleteDialogView {...props} />
    </>
  )
}
