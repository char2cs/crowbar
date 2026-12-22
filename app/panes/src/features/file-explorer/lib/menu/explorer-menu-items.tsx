import {
  CaretDoubleUp,
  Copy,
  CopySimple,
  PencilSimple as Edit,
  FilePlus,
  FileText,
  FolderMinus,
  FolderOpen,
  FolderPlus,
  FolderSimplePlus,
  Image as ImageIcon,
  Info,
  Link,
  ArrowClockwise as RefreshCw,
  Scissors,
  TerminalWindow as Terminal,
  Trash,
  UploadSimple,
} from '@phosphor-icons/react'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { readDocument, workspaceRef } from '@/lib/api/document/documents'
import { report } from '@/lib/errors/report'
import { ENV_TEMPLATE_TARGETS, isEnvFileName } from '@/features/file-explorer/lib/env/env-template'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { getBaseName, getRelativePath, joinPath } from '@/lib/file/file-paths'
import type { ExplorerMenuContext } from './explorer-menu-context'
import type { FileFeedbackKind } from '../file-feedback-kind'

const FEEDBACK_ERROR: FileFeedbackKind = 'err'

const menuIconSpacer = <span aria-hidden="true" />

function separator(id: string): ContextMenuItem {
  return { id, label: '', separator: true, onClick: () => {} }
}

function isRootTarget(ctx: ExplorerMenuContext): boolean {
  return ctx.isWorkspaceRootPath?.(ctx.path) ?? false
}

function dirTargetPath(ctx: ExplorerMenuContext): string {
  return isRootTarget(ctx) ? '' : ctx.path
}

function absolutePathOf(ctx: ExplorerMenuContext): string {
  const { rootFolderPath, path } = ctx
  return rootFolderPath && !path.startsWith(rootFolderPath) ? joinPath(rootFolderPath, path) : path
}

async function copyFileContent(workspaceId: string, path: string): Promise<void> {
  try {
    const { text } = await readDocument(workspaceRef(workspaceId, path))
    await navigator.clipboard.writeText(text)
  } catch (err) {
    report(err, { action: 'Copy the file content' })
  }
}

function copyToClipboard(ctx: ExplorerMenuContext, text: string, success: FileFeedbackKind): void {
  navigator.clipboard.writeText(text).then(
    () => ctx.flashFeedback(ctx.path, success),
    () => ctx.flashFeedback(ctx.path, FEEDBACK_ERROR),
  )
}

function collapseTree(ctx: ExplorerMenuContext): void {
  const treeStore = useFileTreeStore.getState()
  const wsId = ctx.workspaceId ?? ''
  if (isRootTarget(ctx)) return treeStore.collapseAll(wsId)
  treeStore.collapsePath(wsId, ctx.path)
}

function openTerminal(ctx: ExplorerMenuContext): void {
  if (!ctx.workspaceId) return
  const workingDirectory = dirTargetPath(ctx)
  windowPaneStore.getState().bufferActions.openContent({
    type: 'terminal',
    name: getBaseName(workingDirectory, 'terminal'),
    workingDirectory,
    workspaceId: ctx.workspaceId,
  })
}

function revealInFinder(ctx: ExplorerMenuContext): void {
  ctx.onRevealInFinder?.(absolutePathOf(ctx))
}

function createItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  if (ctx.isLocked) return []
  const dir = dirTargetPath(ctx)
  return [
    {
      id: 'new-file',
      label: 'New File',
      icon: <FilePlus />,
      onClick: () => ctx.onStartInlineEditing(dir, 'file'),
    },
    {
      id: 'new-folder',
      label: 'New Folder',
      icon: <FolderPlus />,
      onClick: () => ctx.onStartInlineEditing(dir, 'directory'),
    },
  ]
}

function uploadItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { onUploadFile, workspaceId, isLocked } = ctx
  const canUpload = onUploadFile && workspaceId && !isLocked
  if (!canUpload) return []
  return [
    {
      id: 'upload-file',
      label: 'Upload File',
      icon: <UploadSimple />,
      onClick: () => onUploadFile(dirTargetPath(ctx)),
    },
  ]
}

function browseItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const dir = dirTargetPath(ctx)
  return [
    {
      id: 'refresh',
      label: 'Refresh',
      icon: <RefreshCw />,
      onClick: () => void ctx.onRefreshDirectory?.(dir),
    },
    {
      id: 'open-all-files',
      label: 'Open All Files',
      icon: <FolderOpen />,
      onClick: () => void ctx.onOpenAllFilesInDirectory(dir),
    },
    {
      id: 'collapse-all',
      label: 'Collapse All',
      icon: <CaretDoubleUp />,
      onClick: () => collapseTree(ctx),
    },
    {
      id: 'open-terminal',
      label: 'Open in Terminal',
      icon: <Terminal />,
      onClick: () => openTerminal(ctx),
    },
  ]
}

function generateImageItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { onGenerateImage, path } = ctx
  if (!onGenerateImage) return []
  return [
    {
      id: 'generate-image',
      label: 'Generate Image',
      icon: <ImageIcon />,
      onClick: () => onGenerateImage(path),
    },
  ]
}

function addFolderItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { onAddFolderToWorkspace } = ctx
  if (!isRootTarget(ctx) || !onAddFolderToWorkspace) return []
  return [
    {
      id: 'add-folder-to-workspace',
      label: 'Add Folder to Workspace',
      icon: <FolderSimplePlus />,
      onClick: () => onAddFolderToWorkspace(),
    },
  ]
}

function directoryItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  return [
    ...createItems(ctx),
    ...uploadItems(ctx),
    ...browseItems(ctx),
    ...generateImageItems(ctx),
    ...addFolderItems(ctx),
    separator('sep-dir'),
  ]
}

function copyContentItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { workspaceId, path } = ctx
  if (!workspaceId) return []
  return [
    {
      id: 'copy-content',
      label: 'Copy Content',
      icon: <Copy />,
      onClick: () => void copyFileContent(workspaceId, path),
    },
  ]
}

function envTemplateItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const canCreate = Boolean(ctx.workspaceId && ctx.onCreateNewFileInDirectory) && !ctx.isLocked
  if (!canCreate || !isEnvFileName(getBaseName(ctx.path, ''))) return []
  return [
    separator('sep-env-template'),
    ...ENV_TEMPLATE_TARGETS.map((target, index) => ({
      id: target.id,
      label: target.label,
      icon: index === 0 ? <FilePlus /> : menuIconSpacer,
      onClick: () => void ctx.createEnvTemplateFile(ctx.path, target.fileName),
    })),
  ]
}

function fileItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  return [
    {
      id: 'open',
      label: 'Open',
      icon: <FolderOpen />,
      onClick: () => ctx.onFileSelect(ctx.path, 'file'),
    },
    ...copyContentItems(ctx),
    ...envTemplateItems(ctx),
    {
      id: 'properties',
      label: 'Properties',
      icon: <Info />,
      onClick: () => ctx.showProperties(ctx.path),
    },
    separator('sep-file'),
  ]
}

function pathItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const copyRelative = () =>
    copyToClipboard(ctx, getRelativePath(ctx.path, ctx.rootFolderPath) || '.', 'copied-rel')
  return [
    {
      id: 'copy-path',
      label: 'Copy Path',
      icon: <Link />,
      onClick: () => copyToClipboard(ctx, absolutePathOf(ctx), 'copied-path'),
    },
    {
      id: 'copy-relative-path',
      label: 'Copy Relative Path',
      icon: <FileText />,
      onClick: copyRelative,
    },
    ...(ctx.onRevealInFinder
      ? [
          {
            id: 'reveal',
            label: 'Reveal in Finder',
            icon: <FolderOpen />,
            onClick: () => revealInFinder(ctx),
          },
        ]
      : []),
  ]
}

function clipboardItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const staged = [{ path: ctx.path, is_dir: ctx.isDir }]
  const { clipboardActions, workspaceId } = ctx
  return [
    {
      id: 'copy',
      label: 'Copy',
      icon: <Copy />,
      onClick: () => void clipboardActions.copy(staged, workspaceId),
    },
    ...(ctx.isLocked
      ? []
      : [
          {
            id: 'cut',
            label: 'Cut',
            icon: <Scissors />,
            onClick: () => void clipboardActions.cut(staged, workspaceId),
          },
        ]),
  ]
}

function removeFromWorkspaceItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { onRemoveFolderFromWorkspace, canRemoveWorkspaceRootPath, path } = ctx
  if (!onRemoveFolderFromWorkspace || !canRemoveWorkspaceRootPath?.(path)) return []
  return [
    {
      id: 'remove-from-workspace',
      label: 'Remove From Workspace',
      icon: <FolderMinus />,
      onClick: () => onRemoveFolderFromWorkspace(path),
    },
  ]
}

function duplicateItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const { onDuplicatePath, path } = ctx
  if (!onDuplicatePath) return []
  return [
    {
      id: 'duplicate',
      label: 'Duplicate',
      icon: <CopySimple />,
      onClick: () => onDuplicatePath(path),
    },
  ]
}

function managementItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  const isProtectedRoot = ctx.isDir && ctx.isWorkspaceRootPath?.(ctx.path)
  if (isProtectedRoot || ctx.isLocked) return []
  return [
    ...duplicateItems(ctx),
    {
      id: 'rename',
      label: 'Rename',
      icon: <Edit />,
      onClick: () => ctx.onRenamePath?.(ctx.path),
    },
    separator('sep-end'),
    {
      id: 'delete',
      label: 'Delete',
      icon: <Trash />,
      className: 'text-red-400',
      onClick: () => ctx.onDeleteRequested({ path: ctx.path, isDir: ctx.isDir }),
    },
  ]
}

export function buildExplorerMenuItems(ctx: ExplorerMenuContext): ContextMenuItem[] {
  return [
    ...(ctx.isDir ? directoryItems(ctx) : fileItems(ctx)),
    ...pathItems(ctx),
    ...clipboardItems(ctx),
    ...removeFromWorkspaceItems(ctx),
    ...managementItems(ctx),
  ]
}
