import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { copyItem, defaultBrowserItem } from '@/components/ui/link/link-menu'
import { hasNativeMenu, showNativeMenu } from '@/components/ui/context-menu/native-menu'
import { refuseRemoteLoopback } from '@/lib/workspace/workspace-link'
import type { TerminalView } from '../session/terminal-view'

function openInCrowbarBrowser(url: string, view: TerminalView): void {
  const { workspaceId, paneId } = view
  if (paneId === undefined || refuseRemoteLoopback(url, workspaceId)) return
  windowPaneStore
    .getState()
    .bufferActions.openContent({ type: 'browser', url, workspaceId }, { paneId })
}

export async function showTerminalUrlMenu(
  url: string,
  position: { x: number; y: number },
  view: TerminalView,
): Promise<void> {
  const inDefaultBrowser = defaultBrowserItem(url, view.workspaceId)
  if (!hasNativeMenu()) {
    inDefaultBrowser.onClick()
    return
  }
  const items: ContextMenuItem[] = [
    inDefaultBrowser,
    {
      id: 'open-crowbar-browser',
      label: 'Open in Crowbar Browser',
      disabled: view.paneId === undefined,
      onClick: () => openInCrowbarBrowser(url, view),
    },
    copyItem('copy-link', 'Copy Link', url),
  ]
  try {
    await showNativeMenu(items, position)
  } catch (error) {
    console.error('Failed to show link menu:', error)
  }
}
