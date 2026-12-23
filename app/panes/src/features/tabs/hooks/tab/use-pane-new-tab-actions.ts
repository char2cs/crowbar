import { useMemo } from 'react'
import { ensurePaneChatThenOpen, openNewTabPage } from '@/features/panes/lib/pane-command-actions'
import { openUntitledDocument } from '@/features/editor/documents/open/open-document'
import { useBufferActions } from '@/features/workspace/stores/hooks/use-buffer-store'
import { browserHomepage } from '@/features/browser/lib/address/homepage'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

type OpenContent = ReturnType<typeof useBufferActions>['openContent']
type Opener = (target: string, tabWsId: string) => void

function placement(target: string, replaceTabId: string | undefined) {
  return replaceTabId ? { paneId: target, replaceTabId } : { paneId: target }
}

function openInPane(wsId: string | null | undefined, paneId: string, open: Opener): void {
  if (!wsId) return
  ensurePaneChatThenOpen(wsId, paneId, open)
}

function fileOpener(replaceTabId: string | undefined): Opener {
  return (target, tabWsId) => {
    void openUntitledDocument(tabWsId, target, replaceTabId)
  }
}

function terminalOpener(openContent: OpenContent, replaceTabId: string | undefined): Opener {
  return (target, tabWsId) =>
    openContent({ type: 'terminal', workspaceId: tabWsId }, placement(target, replaceTabId))
}

function browserOpener(openContent: OpenContent, replaceTabId: string | undefined): Opener {
  return (target, tabWsId) =>
    openContent(
      {
        type: 'browser',
        url: browserHomepage(useSettingsStore.getState().settings),
        workspaceId: tabWsId,
      },
      placement(target, replaceTabId),
    )
}

export function usePaneNewTabActions(
  wsId: string | null | undefined,
  paneId: string,
  replaceTabId?: string,
) {
  const { openContent } = useBufferActions()
  return useMemo(
    () => ({
      onNewTab: () => openNewTabPage(wsId, paneId),
      onNewFile: () => openInPane(wsId, paneId, fileOpener(replaceTabId)),
      onNewTerminal: () => openInPane(wsId, paneId, terminalOpener(openContent, replaceTabId)),
      onNewBrowser: () => openInPane(wsId, paneId, browserOpener(openContent, replaceTabId)),
    }),
    [wsId, paneId, replaceTabId, openContent],
  )
}
