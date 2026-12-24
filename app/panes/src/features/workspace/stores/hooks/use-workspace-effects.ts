import { useStore } from 'zustand'
import { entityStore } from '@/core/entities/entity/entity-store'
import { entityKey } from '@/core/stream/scope/host-scope'
import {
  useThreadLifecycle,
  useThreadPending,
} from '@/features/agent/pane/frame/use-thread-lifecycle'
import { useKeyListed, useResolvedHost } from '@/lib/host/host-resolve'
import { useWorkspaceFileTree } from './use-workspace-file-tree'

interface WorkspaceEffectsOptions {
  wsId: string
  active: boolean
}

function useFolderBusy(hostId: string, threadId: string): boolean {
  return useStore(entityStore, (s) =>
    Object.entries(s.byKind.folder).some(
      ([key, { data }]) =>
        data.forThread === threadId &&
        !data.detached &&
        data.state.kind === 'busy' &&
        key === entityKey(hostId, data.id),
    ),
  )
}

export function useWorkspaceEffects({ wsId, active }: WorkspaceEffectsOptions) {
  const listed = useKeyListed(wsId)
  const hostId = useResolvedHost({ wsId }) ?? ''
  const pending = useThreadPending(hostId, wsId)
  const failed = useThreadLifecycle(hostId, wsId)?.state === 'failed'
  const folderBusy = useFolderBusy(hostId, wsId)
  const chatScopeReady = listed && !pending && !failed && !folderBusy
  useWorkspaceFileTree({ wsId, active, chatScopeReady })
}
