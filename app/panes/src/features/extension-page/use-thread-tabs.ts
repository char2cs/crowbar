import { useCallback, useMemo } from 'react'
import { useStore } from 'zustand'
import { entityStore } from '@/core/entities/entity/entity-store'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { pageTypeId } from '@/features/extension-page/content/page-type'
import { nativeIconName, pageSpec, threadTabs } from '@/features/extension-page/offered-tabs'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useResolvedHost } from '@/lib/host/host-resolve'
import type { PaneParams } from '@/sdk/pane/pane-params'

export function useThreadTabs(paneId: string, workspaceId: string) {
  const threadId = useStore(windowPaneStore, (s) => s.panes[paneId]?.chatId ?? '')
  const spaceId = useStore(entityStore, () => spaceOfKey(threadId) ?? '')
  const hostId = useResolvedHost({ projectId: spaceId })
  const contributions = useStore(extensionStore, (s) =>
    hostId ? s.hosts[hostId]?.contributions : undefined,
  )
  const tabs = useMemo(
    () => (spaceId && contributions ? threadTabs(contributions) : []),
    [spaceId, contributions],
  )
  const offered = useMemo(
    () =>
      tabs.map(({ extension, tab }) => ({
        id: pageTypeId({ extensionId: extension.id, tabId: tab.id }),
        title: tab.title,
        icon: nativeIconName(tab.icon),
      })),
    [tabs],
  )
  const onOpenPage = useCallback(
    (actionId: string, extra?: PaneParams) => {
      const found = tabs.find(
        ({ extension, tab }) =>
          pageTypeId({ extensionId: extension.id, tabId: tab.id }) === actionId,
      )
      if (!found) return false
      const spec = pageSpec(found, { threadId, workspaceId, extra })
      windowPaneStore.getState().bufferActions.openContent(spec, { paneId })
      return true
    },
    [tabs, threadId, workspaceId, paneId],
  )
  return { offered, onOpenPage }
}

function showIde(): void {
  useMobileScreenStore.getState().setFilesOpen(false)
  useMobileScreenStore.getState().open('ide')
}

export function usePageOpen(extensionId: string, paneId: string, workspaceId: string) {
  const { onOpenPage } = useThreadTabs(paneId, workspaceId)
  return (typeId: string, params: PaneParams) => {
    const opened = typeId.startsWith(`ext.${extensionId}.`) && onOpenPage(typeId, params)
    if (opened) showIde()
    return opened
  }
}
