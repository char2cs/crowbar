import { useCallback, useMemo, useState } from 'react'
import { useEnvTemplateFile } from '@/features/file-explorer/hooks/action/use-env-template-file'
import { FilePropertiesDialog } from '@/features/file-explorer/components/dialog/file-properties-dialog'
import type { ExplorerMenuContext } from '@/features/file-explorer/lib/menu/explorer-menu-context'
import { buildExplorerMenuItems } from '@/features/file-explorer/lib/menu/explorer-menu-items'
import type { ExplorerMenuOptions } from '@/features/file-explorer/lib/menu/explorer-menu-options'
import type { FileFeedbackKind } from '@/features/file-explorer/lib/file-feedback-kind'
import { fileProperties, type FileProperties } from '@/features/file-explorer/lib/file-properties'
import { useFileClipboardStore } from '@/features/file-explorer/stores/file-explorer-clipboard-store'
import type { ContextMenuState } from '@/features/file-system/types/context-menu-state'
import { ContextMenu } from '@/components/ui/context-menu/context-menu'

const MENU_WIDTH = 250
const MENU_HEIGHT = 400
const FEEDBACK_DURATION_MS = 1500
const ENV_CREATED: FileFeedbackKind = 'created'

type FeedbackMap = Map<string, FileFeedbackKind>

interface ContextMenuLayerProps {
  contextMenu: ContextMenuState | null
  contextMenuItems: ReturnType<typeof buildExplorerMenuItems>
  closeContextMenu: () => void
  envOverwriteDialog: React.ReactNode
  propertiesDialog: FileProperties | null
  closePropertiesDialog: () => void
}

function withoutPath(feedback: FeedbackMap, path: string): FeedbackMap {
  const next = new Map(feedback)
  next.delete(path)
  return next
}

function clampMenuPosition(e: React.MouseEvent): { x: number; y: number } {
  const x = e.pageX + MENU_WIDTH > window.innerWidth ? window.innerWidth - MENU_WIDTH : e.pageX
  const y = e.pageY + MENU_HEIGHT > window.innerHeight ? window.innerHeight - MENU_HEIGHT : e.pageY
  return { x, y }
}

function useFileFeedback() {
  const [fileFeedback, setFileFeedback] = useState<FeedbackMap>(new Map())

  const flashFeedback = useCallback((path: string, kind: FileFeedbackKind) => {
    setFileFeedback((prev) => new Map(prev).set(path, kind))
    setTimeout(() => setFileFeedback((prev) => withoutPath(prev, path)), FEEDBACK_DURATION_MS)
  }, [])

  return { fileFeedback, flashFeedback }
}

function contextMenuLayer({
  contextMenu,
  contextMenuItems,
  closeContextMenu,
  envOverwriteDialog,
  propertiesDialog,
  closePropertiesDialog,
}: ContextMenuLayerProps): React.ReactElement {
  return (
    <>
      {contextMenu && (
        <ContextMenu
          isOpen={contextMenu.isOpen === true}
          position={{ x: contextMenu.x ?? 0, y: contextMenu.y ?? 0 }}
          items={contextMenuItems}
          onClose={closeContextMenu}
          className="file-tree-context-menu min-w-[220px]"
        />
      )}

      {envOverwriteDialog}
      {propertiesDialog && (
        <FilePropertiesDialog properties={propertiesDialog} onClose={closePropertiesDialog} />
      )}
    </>
  )
}

type MenuServices = Pick<
  ExplorerMenuContext,
  'clipboardActions' | 'flashFeedback' | 'createEnvTemplateFile' | 'showProperties'
>

function createMenuContext(
  options: ExplorerMenuOptions,
  target: ContextMenuState,
  services: MenuServices,
): ExplorerMenuContext {
  return {
    ...options,
    ...services,
    isLocked: options.isLocked ?? false,
    path: target.path,
    isDir: target.isDir,
  }
}

function useFeedbackEnvTemplate(
  options: ExplorerMenuOptions,
  flashFeedback: (path: string, kind: FileFeedbackKind) => void,
) {
  const { workspaceId, onCreateNewFileInDirectory, onRefreshDirectory } = options
  const onCreated = useCallback((path: string) => flashFeedback(path, ENV_CREATED), [flashFeedback])
  return useEnvTemplateFile({
    workspaceId,
    onCreateNewFileInDirectory,
    onRefreshDirectory,
    onCreated,
  })
}

function useContextMenuState() {
  const [contextMenu, setContextMenu] = useState<ContextMenuState | null>(null)

  const handleContextMenu = useCallback((e: React.MouseEvent, filePath: string, isDir: boolean) => {
    e.preventDefault()
    e.stopPropagation()
    setContextMenu({ ...clampMenuPosition(e), path: filePath, isDir, isOpen: true })
  }, [])

  const closeContextMenu = useCallback(() => {
    setContextMenu((menu) => menu && { ...menu, isOpen: false })
  }, [])

  return { contextMenu, handleContextMenu, closeContextMenu }
}

interface ExplorerMenuItemDeps {
  clipboardActions: MenuServices['clipboardActions']
  flashFeedback: MenuServices['flashFeedback']
  createEnvTemplateFile: MenuServices['createEnvTemplateFile']
  setPropertiesDialog: (properties: FileProperties) => void
}

function useExplorerMenuItems(
  options: ExplorerMenuOptions,
  contextMenu: ContextMenuState | null,
  deps: ExplorerMenuItemDeps,
) {
  const { clipboardActions, flashFeedback, createEnvTemplateFile, setPropertiesDialog } = deps
  const showProperties = useCallback(
    (path: string) => setPropertiesDialog(fileProperties(path)),
    [setPropertiesDialog],
  )
  return useMemo(
    () =>
      contextMenu
        ? buildExplorerMenuItems(
            createMenuContext(options, contextMenu, {
              clipboardActions,
              flashFeedback,
              createEnvTemplateFile,
              showProperties,
            }),
          )
        : [],
    [options, contextMenu, clipboardActions, flashFeedback, createEnvTemplateFile, showProperties],
  )
}

export function useFileExplorerContextMenu(options: ExplorerMenuOptions) {
  const { contextMenu, handleContextMenu, closeContextMenu } = useContextMenuState()
  const [propertiesDialog, setPropertiesDialog] = useState<FileProperties | null>(null)
  const { fileFeedback, flashFeedback } = useFileFeedback()
  const clipboardActions = useFileClipboardStore((state) => state.actions)

  const { createEnvTemplateFile, envOverwriteDialog } = useFeedbackEnvTemplate(
    options,
    flashFeedback,
  )

  const contextMenuItems = useExplorerMenuItems(options, contextMenu, {
    clipboardActions,
    flashFeedback,
    createEnvTemplateFile,
    setPropertiesDialog,
  })

  const hasLayer = contextMenu || envOverwriteDialog || propertiesDialog
  const contextMenuElement = hasLayer
    ? contextMenuLayer({
        contextMenu,
        contextMenuItems,
        closeContextMenu,
        envOverwriteDialog,
        propertiesDialog,
        closePropertiesDialog: () => setPropertiesDialog(null),
      })
    : null

  return { contextMenu, closeContextMenu, handleContextMenu, contextMenuElement, fileFeedback }
}
