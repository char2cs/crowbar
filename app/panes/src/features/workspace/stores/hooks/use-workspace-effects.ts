import { useStore } from 'zustand'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { Folder } from '@/core/entities/wire/folder'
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

const USER_OWNER = 'user'
const MAX_DEPTH = 64

function folderOfThread(s: EntityState, hostId: string, threadId: string): Folder | undefined {
  const keyed = Object.entries(s.byKind.folder).find(
    ([key, { data }]) =>
      data.forThread === threadId && !data.detached && key === entityKey(hostId, data.id),
  )
  if (keyed) return keyed[1].data
  let at = entityOf(s, 'thread', hostId, threadId)?.folderId
  for (let depth = 0; at && depth < MAX_DEPTH; depth++) {
    const folder = entityOf(s, 'folder', hostId, at)
    if (folder?.owner && folder.owner !== USER_OWNER) return folder
    at = folder?.parentId
  }
  return undefined
}

export function useWorkspaceEffects({ wsId, active }: WorkspaceEffectsOptions) {
  const listed = useKeyListed(wsId)
  const hostId = useResolvedHost({ wsId }) ?? ''
  const pending = useThreadPending(hostId, wsId)
  const failed = useThreadLifecycle(hostId, wsId)?.state === 'failed'
  const folderBusy = useStore(
    entityStore,
    (s) => folderOfThread(s, hostId, wsId)?.state.kind === 'busy',
  )
  const chatScopeReady = listed && !pending && !failed && !folderBusy
  useWorkspaceFileTree({ wsId, active, chatScopeReady })
}
