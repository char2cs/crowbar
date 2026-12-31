import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { copyItem, crowbarBrowserItem, defaultBrowserItem } from '@/components/ui/link/link-menu'
import { hasNativeMenu, showNativeMenu } from '@/components/ui/context-menu/native-menu'
import type { TerminalView } from '../terminal-view'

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
    { ...crowbarBrowserItem(url, view.workspaceId), disabled: view.paneId === undefined },
    copyItem('copy-link', 'Copy Link', url),
  ]
  try {
    await showNativeMenu(items, position)
  } catch (error) {
    console.error('Failed to show link menu:', error)
  }
}
