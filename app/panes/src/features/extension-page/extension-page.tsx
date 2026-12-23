import { useStore } from 'zustand'
import { Button } from '@/components/ui/button/button'
import { entityStore } from '@/core/entities/entity/entity-store'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { pageTypeId } from '@/features/extension-page/content/page-type'
import type { ExtensionPageContent } from '@/features/extension-page/content/extension-page-content'
import { PageFrame } from '@/features/extension-page/frame/page-frame'
import { threadFolderId } from '@/features/extension-page/thread-folder'
import { usePageCommands } from '@/features/extension-page/use-page-commands'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { useResolvedHost } from '@/lib/host/host-resolve'

interface ExtensionPageProps {
  content: ExtensionPageContent
  paneId: string
  active: boolean
}

interface PlacedPageProps extends ExtensionPageProps {
  hostId: string
  spaceId: string
  entry: string
}

function SwitchedOff({ name }: { name: string }) {
  return (
    <div className="flex h-full flex-col items-center justify-center gap-3">
      <p className="text-muted-foreground">{name} is off</p>
      <Button
        variant="outline"
        size="sm"
        onClick={() => useUIState.getState().openSettingsDialog('extensions')}
      >
        Open Settings
      </Button>
    </div>
  )
}

function PlacedPage({ content, paneId, active, hostId, spaceId, entry }: PlacedPageProps) {
  const { extensionId, params, state, name, id, workspaceId } = content
  const threadId = params.threadId
  const typeId = pageTypeId(content)
  const folderId = useStore(entityStore, (s) => threadFolderId(s, hostId, threadId ?? ''))
  const owner = { extensionId, typeId, hostId, spaceId, folderId, threadId }
  const command = usePageCommands({ owner, paneId, workspaceId })
  const keep = windowPaneStore.getState().bufferActions.patchExtensionPage

  return (
    <PageFrame
      owner={owner}
      entry={entry}
      paneId={id}
      title={name}
      params={params}
      state={state}
      active={active}
      keepState={(next) => keep(id, { state: next })}
      keepTitle={(title) => keep(id, { title })}
      command={command}
    />
  )
}

export function ExtensionPage(props: ExtensionPageProps) {
  const { extensionId, extensionName, tabId, params } = props.content
  const spaceId = useStore(entityStore, () => spaceOfKey(params.threadId ?? '') ?? null)
  const hostId = useResolvedHost({ projectId: spaceId ?? '' })
  const host = useStore(extensionStore, (s) => (hostId ? s.hosts[hostId] : undefined))
  const tab = host?.contributions
    .find((extension) => extension.id === extensionId)
    ?.ideTabs.find((declared) => declared.id === tabId)

  const answered = spaceId && hostId && host?.listed
  if (!answered) return null
  if (!tab) return <SwitchedOff name={extensionName} />
  return <PlacedPage {...props} hostId={hostId} spaceId={spaceId} entry={tab.entry} />
}
