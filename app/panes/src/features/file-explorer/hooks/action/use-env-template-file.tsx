import { Warning } from '@phosphor-icons/react'
import { useCallback, useMemo, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button/button'
import { AppDialog as Dialog } from '@/components/ui/dialog-host/app-dialog'
import { findDocumentBuffer } from '@/features/editor/documents/open/open-document'
import { buildEnvTemplateContent } from '@/features/file-explorer/lib/env/env-template'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import {
  readDocument,
  workspaceRef,
  writeDocument,
  type DocumentRef,
} from '@/lib/api/document/documents'
import { problemOf } from '@/lib/errors/problem/problem'
import { report } from '@/lib/errors/report'
import { getDirName, joinPath } from '@/lib/file/file-paths'

type CreateFileHandler = (
  directoryPath: string,
  fileName: string,
) => void | string | Promise<string | undefined>

const ASK_FIRST = 'ask'
const OVERWRITE = 'overwrite'

type ExistingFilePolicy = typeof ASK_FIRST | typeof OVERWRITE

interface UseEnvTemplateFileOptions {
  workspaceId: string | null
  onCreateNewFileInDirectory?: CreateFileHandler
  onRefreshDirectory?: (path: string) => void
  onCreated: (path: string) => void
}

interface EnvOverwriteDialogState {
  sourcePath: string
  targetFileName: string
}

interface EnvTemplateContext extends UseEnvTemplateFileOptions {
  askOverwrite: (request: EnvOverwriteDialogState) => void
}

interface TemplateWrite {
  workspaceId: string
  createFile: CreateFileHandler
  sourcePath: string
  directoryPath: string
  targetPath: string
  targetFileName: string
  targetExists: boolean
}

async function documentExists(ref: DocumentRef): Promise<boolean> {
  try {
    await readDocument(ref)
    return true
  } catch (err) {
    if (problemOf(err).code === 'not_found') return false
    throw err
  }
}

function syncOpenBuffer(ref: DocumentRef, content: string): void {
  const createdBuffer = findDocumentBuffer(ref)
  if (!createdBuffer) return
  windowPaneStore.setState((state) => ({
    ...state,
    buffers: state.buffers.map((b) =>
      b.id === createdBuffer.id && 'content' in b ? { ...b, content } : b,
    ),
  }))
}

async function writeTemplate(write: TemplateWrite): Promise<string> {
  const { workspaceId, createFile, sourcePath, directoryPath, targetPath, targetFileName } = write
  const { text: sourceContent } = await readDocument(workspaceRef(workspaceId, sourcePath))
  const templateContent = buildEnvTemplateContent(sourceContent)
  const createdPath = write.targetExists
    ? targetPath
    : (await Promise.resolve(createFile(directoryPath, targetFileName))) || targetPath
  const createdRef = workspaceRef(workspaceId, createdPath)
  await writeDocument(createdRef, templateContent)
  syncOpenBuffer(createdRef, templateContent)
  return createdPath
}

async function createFromSource(
  context: EnvTemplateContext,
  write: Omit<TemplateWrite, 'targetExists'>,
  policy: ExistingFilePolicy,
): Promise<void> {
  const targetExists = await documentExists(workspaceRef(write.workspaceId, write.targetPath))
  if (targetExists && policy === ASK_FIRST) {
    context.askOverwrite({ sourcePath: write.sourcePath, targetFileName: write.targetFileName })
    return
  }
  const createdPath = await writeTemplate({ ...write, targetExists })
  context.onRefreshDirectory?.(write.directoryPath)
  context.onCreated(createdPath)
}

async function createEnvTemplate(
  context: EnvTemplateContext,
  sourcePath: string,
  targetFileName: string,
  policy: ExistingFilePolicy,
): Promise<void> {
  const { workspaceId, onCreateNewFileInDirectory: createFile } = context
  if (!createFile || !workspaceId) return
  const directoryPath = getDirName(sourcePath)
  const targetPath = joinPath(directoryPath, targetFileName)
  if (targetPath === sourcePath) return

  const write = { workspaceId, createFile, sourcePath, directoryPath, targetPath, targetFileName }
  try {
    await createFromSource(context, write, policy)
  } catch (err) {
    report(err, { action: `Create ${targetFileName}` })
  }
}

interface EnvOverwriteDialogProps {
  pending: EnvOverwriteDialogState
  onCancel: () => void
  onConfirm: () => void
}

function EnvOverwriteDialog({ pending, onCancel, onConfirm }: EnvOverwriteDialogProps) {
  return (
    <Dialog
      title="Overwrite Env File"
      icon={Warning}
      onClose={onCancel}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={onConfirm} compact>
            Overwrite
          </Button>
        </>
      }
    >
      <p className="ui-font ui-text-sm text-foreground">
        {pending.targetFileName} already exists. Overwrite it?
      </p>
    </Dialog>
  )
}

export function useEnvTemplateFile({
  workspaceId,
  onCreateNewFileInDirectory,
  onRefreshDirectory,
  onCreated,
}: UseEnvTemplateFileOptions): {
  createEnvTemplateFile: (sourcePath: string, targetFileName: string) => Promise<void>
  envOverwriteDialog: ReactNode
} {
  const [pending, setPending] = useState<EnvOverwriteDialogState | null>(null)

  const context = useMemo<EnvTemplateContext>(
    () => ({
      workspaceId,
      onCreateNewFileInDirectory,
      onRefreshDirectory,
      onCreated,
      askOverwrite: setPending,
    }),
    [onCreateNewFileInDirectory, onRefreshDirectory, onCreated, workspaceId],
  )

  const createEnvTemplateFile = useCallback(
    (sourcePath: string, targetFileName: string) =>
      createEnvTemplate(context, sourcePath, targetFileName, ASK_FIRST),
    [context],
  )

  const confirmOverwrite = () => {
    if (!pending) return
    setPending(null)
    void createEnvTemplate(context, pending.sourcePath, pending.targetFileName, OVERWRITE)
  }

  const envOverwriteDialog = pending ? (
    <EnvOverwriteDialog
      pending={pending}
      onCancel={() => setPending(null)}
      onConfirm={confirmOverwrite}
    />
  ) : null

  return { createEnvTemplateFile, envOverwriteDialog }
}
