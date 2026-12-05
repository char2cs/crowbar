import { createContext, useContext } from 'react'
import type { ContextMenuItem } from '@/components/ui/context-menu'
import { copyItem, defaultBrowserItem, reportLinkFailure } from '@/lib/link-menu-items'
import { hasNativeMenu, showNativeMenu } from '@/lib/native-menu'
import { isWebLink, openWorkspaceLink, openWorkspaceLinkInBrowserTab } from '@/lib/workspace-link'

const EXTERNAL_SCHEME = /^(?:https?|mailto|tel):/i

function isExternalUrl(url: string): boolean {
  return url.startsWith('//') || EXTERNAL_SCHEME.test(url)
}

export const LinkWorkspaceContext = createContext<string | null>(null)

export function useLinkWorkspace(): string | null {
  return useContext(LinkWorkspaceContext)
}

type LinkEvent = Pick<MouseEvent, 'preventDefault' | 'stopPropagation'>

export function handleMarkdownAnchorClick(
  event: LinkEvent & Pick<MouseEvent, 'metaKey' | 'ctrlKey'>,
  href: string | null | undefined,
  wsId: string | null,
  openFile?: (href: string) => void,
): void {
  if (!href) return
  event.preventDefault()
  event.stopPropagation()
  if (!isExternalUrl(href)) {
    openFile?.(href)
    return
  }
  const open = event.metaKey || event.ctrlKey ? openWorkspaceLink : openWorkspaceLinkInBrowserTab
  reportLinkFailure(open(href, wsId))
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

function linkMenu(
  href: string,
  wsId: string | null,
  openFile: ((href: string) => void) | undefined,
): ContextMenuItem[] | null {
  if (isExternalUrl(href)) {
    const open: ContextMenuItem = {
      id: 'open-link',
      label: 'Open Link',
      onClick: () => reportLinkFailure(openWorkspaceLinkInBrowserTab(href, wsId)),
    }
    const inDefault = isWebLink(href) ? [defaultBrowserItem(href, wsId)] : []
    return [open, ...inDefault, copyItem('copy-link', 'Copy Link', href)]
  }
  if (!openFile || href.startsWith('#')) return null
  return [
    { id: 'open-file', label: 'Open File', onClick: () => openFile(href) },
    copyItem('copy-path', 'Copy Path', filePathOf(href)),
  ]
}

export function handleMarkdownAnchorContextMenu(
  event: LinkEvent & Pick<MouseEvent, 'clientX' | 'clientY'>,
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
