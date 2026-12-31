import type { ContextMenuItem } from '@/lib/interaction/context-menu-item'
import { hasNativeMenu, showNativeMenu } from '@/components/ui/context-menu/native-menu'
import { toast } from '@/features/window/stores/notice/toast-store'
import { isExternalUrl, reportLinkFailure } from '@/lib/markdown/markdown-link'
import {
  isWebLink,
  openWorkspaceLink,
  openWorkspaceLinkInBrowserTab,
} from '@/lib/workspace/workspace-link'

export function crowbarBrowserItem(url: string, wsId: string | null): ContextMenuItem {
  return {
    id: 'open-crowbar-browser',
    label: 'Open in Crowbar Browser',
    onClick: () => reportLinkFailure(openWorkspaceLinkInBrowserTab(url, wsId)),
  }
}

export function defaultBrowserItem(url: string, wsId: string | null): ContextMenuItem {
  return {
    id: 'open-default-browser',
    label: 'Open in Default Browser',
    onClick: () => reportLinkFailure(openWorkspaceLink(url, wsId)),
  }
}

function copyText(label: string, text: string): void {
  navigator.clipboard
    .writeText(text)
    .catch(() => toast.error(`Could not ${label.toLowerCase()}`, text))
}

export function copyItem(id: string, label: string, text: string): ContextMenuItem {
  return { id, label, onClick: () => copyText(label, text) }
}

function filePathOf(href: string): string {
  if (!/^file:/i.test(href)) return href
  const path = new URL(href).pathname
  try {
    return decodeURIComponent(path)
  } catch {
    return path
  }
}

function openLinkItem(href: string, wsId: string | null): ContextMenuItem {
  return {
    id: 'open-link',
    label: 'Open Link',
    onClick: () => reportLinkFailure(openWorkspaceLinkInBrowserTab(href, wsId)),
  }
}

function webLinkMenu(href: string, wsId: string | null): ContextMenuItem[] {
  const inDefault = isWebLink(href) ? [defaultBrowserItem(href, wsId)] : []
  return [openLinkItem(href, wsId), ...inDefault, copyItem('copy-link', 'Copy Link', href)]
}

function linkMenu(
  href: string,
  wsId: string | null,
  openFile: ((href: string) => void) | undefined,
): ContextMenuItem[] | null {
  if (isExternalUrl(href)) return webLinkMenu(href, wsId)
  if (!openFile || href.startsWith('#')) return null
  return [
    { id: 'open-file', label: 'Open File', onClick: () => openFile(href) },
    copyItem('copy-path', 'Copy Path', filePathOf(href)),
  ]
}

export function handleMarkdownAnchorContextMenu(
  event: Pick<MouseEvent, 'preventDefault' | 'stopPropagation' | 'clientX' | 'clientY'>,
  href: string | null | undefined,
  wsId: string | null,
  openFile?: (href: string) => void,
): void {
  const items = href ? linkMenu(href, wsId, openFile) : null
  if (!items || !hasNativeMenu()) return
  event.preventDefault()
  event.stopPropagation()
  showNativeMenu(items, { x: event.clientX, y: event.clientY }).catch((error: unknown) => {
    console.error('Failed to show link menu:', error)
  })
}
