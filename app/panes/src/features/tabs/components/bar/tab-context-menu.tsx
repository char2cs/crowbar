import {
  Copy,
  FolderOpen,
  PencilSimpleLine,
  PushPin as Pin,
  PushPinSlash as PinOff,
  ArrowCounterClockwise as RotateCcw,
  TerminalWindow as Terminal,
  X,
} from '@phosphor-icons/react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { isEditorContent, isVirtualContent } from '@/features/panes/types/content/pane-content'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import { stripControlChars } from '@/features/terminal/lib/input/control-chars'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ContextMenu } from '@/components/ui/context-menu/context-menu'
import { type ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { primitivePrompt } from '@/components/ui/primitive-dialog/primitive-dialog'
import { getBaseName, getDirName } from '@/lib/file/file-paths'
import Keybinding from '@/components/ui/decoration/keybinding'
import { IS_MAC } from '@/lib/shell/platform'

const closeKeys = [IS_MAC ? 'Cmd' : 'Ctrl', 'W']
const TERMINAL_TYPE = 'terminal'
const NOTHING = () => {}
const SEPARATOR: Omit<ContextMenuItem, 'id'> = { label: '', separator: true, onClick: NOTHING }

interface TabContextMenuProps {
  isOpen: boolean
  position: { x: number; y: number }
  buffer: PaneContent | null
  onClose: () => void
  onPin: (bufferId: string) => void
  onCloseTab: (bufferId: string) => void
  onCloseOthers: (bufferId: string) => void
  onCloseAll: () => void
  onCloseToRight: (bufferId: string) => void
  onCopyPath?: (path: string) => void
  onCopyRelativePath?: (path: string) => void
  onReload?: (bufferId: string) => void
  onRevealInFinder?: (path: string) => void
}

function pinItem(buffer: PaneContent, onPin: (bufferId: string) => void): ContextMenuItem {
  return {
    id: 'pin',
    label: buffer.isPinned ? 'Unpin Tab' : 'Pin Tab',
    icon: buffer.isPinned ? <PinOff /> : <Pin />,
    onClick: () => onPin(buffer.id),
  }
}

async function renameTerminal(buffer: PaneContent & { type: typeof TERMINAL_TYPE }) {
  const rawName = await primitivePrompt('Enter a terminal name:', {
    title: 'Rename Terminal',
    defaultValue: buffer.name,
    placeholder: 'Terminal name',
    confirmLabel: 'Rename',
  })
  const nextName = rawName ? stripControlChars(rawName).trim() : ''
  if (!nextName) return
  useTerminalStore.getState().updateSession(buffer.sessionId, { name: nextName, customName: true })
  windowPaneStore.setState((state) => ({
    buffers: state.buffers.map((b) => (b.id === buffer.id ? { ...b, name: nextName } : b)),
  }))
}

function renameItems(buffer: PaneContent): ContextMenuItem[] {
  if (buffer.type !== TERMINAL_TYPE) return []
  return [
    {
      id: 'rename-terminal',
      label: 'Rename',
      icon: <PencilSimpleLine />,
      onClick: () => renameTerminal(buffer),
    },
  ]
}

async function copyPath(path: string, onCopyPath: ((path: string) => void) | undefined) {
  if (onCopyPath) return onCopyPath(path)
  try {
    await navigator.clipboard.writeText(path)
  } catch (error) {
    console.error('Failed to copy path:', error)
  }
}

function copyItems(
  path: string,
  onCopyPath: ((path: string) => void) | undefined,
  onCopyRelativePath: ((path: string) => void) | undefined,
): ContextMenuItem[] {
  return [
    {
      id: 'copy-path',
      label: 'Copy Path',
      icon: <Copy />,
      onClick: () => copyPath(path, onCopyPath),
    },
    {
      id: 'copy-relative-path',
      label: 'Copy Relative Path',
      icon: <Copy />,
      onClick: () => onCopyRelativePath?.(path),
    },
  ]
}

function revealItems(
  path: string,
  onRevealInFinder: ((path: string) => void) | undefined,
): ContextMenuItem[] {
  if (!onRevealInFinder) return []
  return [
    {
      id: 'reveal',
      label: 'Reveal in Finder',
      icon: <FolderOpen />,
      onClick: () => onRevealInFinder(path),
    },
  ]
}

function openInTerminal(buffer: PaneContent, path: string) {
  const dirPath = getDirName(path)
  windowPaneStore.getState().bufferActions.openContent({
    type: TERMINAL_TYPE,
    name: getBaseName(dirPath, TERMINAL_TYPE),
    workingDirectory: dirPath,
    workspaceId: buffer.workspaceId,
  })
}

function terminalItems(buffer: PaneContent, path: string): ContextMenuItem[] {
  const hasDirectory = !isVirtualContent(buffer) && !path.includes('://')
  if (!hasDirectory) return []
  return [
    {
      id: 'terminal',
      label: 'Open in Terminal',
      icon: <Terminal />,
      onClick: () => openInTerminal(buffer, path),
    },
  ]
}

function reloadItems(
  buffer: PaneContent,
  onReload: ((bufferId: string) => void) | undefined,
): ContextMenuItem[] {
  if (!isEditorContent(buffer) || buffer.isVirtual) return []
  return [
    { id: 'reload', label: 'Reload', icon: <RotateCcw />, onClick: () => onReload?.(buffer.id) },
  ]
}

function closeItems(
  buffer: PaneContent,
  { onCloseTab, onCloseOthers, onCloseToRight, onCloseAll }: TabContextMenuProps,
): ContextMenuItem[] {
  return [
    {
      id: 'close',
      label: 'Close',
      icon: <X />,
      keybinding: <Keybinding keys={closeKeys} className="opacity-60" />,
      onClick: () => onCloseTab(buffer.id),
    },
    { id: 'close-others', label: 'Close Others', onClick: () => onCloseOthers(buffer.id) },
    { id: 'close-right', label: 'Close to Right', onClick: () => onCloseToRight(buffer.id) },
    { id: 'close-all', label: 'Close All', onClick: onCloseAll },
  ]
}

const TabContextMenu = (props: TabContextMenuProps) => {
  const { isOpen, position, buffer, onClose } = props
  if (!buffer) return null
  const path = buffer.path ?? ''
  const items: ContextMenuItem[] = [
    pinItem(buffer, props.onPin),
    ...renameItems(buffer),
    { id: 'sep-1', ...SEPARATOR },
    ...copyItems(path, props.onCopyPath, props.onCopyRelativePath),
    ...revealItems(path, props.onRevealInFinder),
    ...terminalItems(buffer, path),
    ...reloadItems(buffer, props.onReload),
    { id: 'sep-3', ...SEPARATOR },
    ...closeItems(buffer, props),
  ]

  return <ContextMenu isOpen={isOpen} position={position} items={items} onClose={onClose} />
}

export default TabContextMenu
