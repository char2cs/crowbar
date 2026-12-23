import { useStore } from 'zustand'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ExtensionsSettings } from '@/features/settings/components/extensions/extensions-settings'
import { changeOf } from '@/features/settings/lib/extensions/extension-change'
import { useHostExtensions } from '@/features/settings/lib/extensions/use-host-extensions'
import { useResolvedHost } from '@/lib/host/host-resolve'

function HostExtensions({ hostId, spaceId }: { hostId: string; spaceId?: string }) {
  const paired = useHostConfigStore((s) => s.hosts.find((h) => h.id === hostId)?.name)
  const hostName = paired ?? LOCAL_HOST.name
  const remoteName = hostId === LOCAL_HOST.id ? undefined : hostName
  const { status, extensions, change } = useHostExtensions(hostId, remoteName, spaceId)

  return (
    <ExtensionsSettings
      snapshot={{ hostId, hostName, status, extensions }}
      send={(intent) => change(changeOf(intent))}
    />
  )
}

export function ExtensionsTab() {
  const spaceId = useStore(windowPaneStore, (s) => s.activeProjectId ?? undefined)
  const hostId = useResolvedHost({ projectId: spaceId ?? '' }) ?? LOCAL_HOST.id
  return <HostExtensions key={hostId} hostId={hostId} spaceId={spaceId} />
}
