import type { ContextMenuItem } from '@/components/ui/context-menu'
import { toast } from '@/features/window/stores/toast-store'
import { openWorkspaceLink } from '@/lib/workspace-link'

export function reportLinkFailure(opening: Promise<void>): void {
  opening.catch((error: unknown) => {
    console.error('Failed to open link:', error)
  })
}

export function defaultBrowserItem(url: string, wsId: string | null): ContextMenuItem {
  return {
    id: 'open-default-browser',
    label: 'Open in Default Browser',
    onClick: () => reportLinkFailure(openWorkspaceLink(url, wsId)),
  }
}

export function copyItem(id: string, label: string, text: string): ContextMenuItem {
  return {
    id,
    label,
    onClick: () => {
      navigator.clipboard
        .writeText(text)
        .catch(() => toast.error(`Could not ${label.toLowerCase()}`, text))
    },
  }
}
