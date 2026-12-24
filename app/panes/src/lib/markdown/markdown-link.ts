import { createContext, useContext } from 'react'
import { report } from '@/lib/errors/report'
import { openWorkspaceLink, openWorkspaceLinkInBrowserTab } from '@/lib/workspace/workspace-link'

const OPEN_FAILED = 'Failed to open link'

const EXTERNAL_SCHEME = /^(?:https?|mailto|tel):/i

export function isExternalUrl(url: string): boolean {
  return url.startsWith('//') || EXTERNAL_SCHEME.test(url)
}

export function reportLinkFailure(opening: Promise<void>): void {
  opening.catch((error: unknown) => report(error, { action: OPEN_FAILED }))
}

export const LinkWorkspaceContext = createContext<string | null>(null)

export function useLinkWorkspace(): string | null {
  return useContext(LinkWorkspaceContext)
}

export function handleMarkdownAnchorClick(
  event: Pick<MouseEvent, 'preventDefault' | 'stopPropagation' | 'metaKey' | 'ctrlKey'>,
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
