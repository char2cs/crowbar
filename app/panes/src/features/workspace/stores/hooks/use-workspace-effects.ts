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

function ownedAbove(
  s: EntityState,
  hostId: string,
  at: string | undefined,
  depth = 0,
): Folder | undefined {
  if (!at || depth >= MAX_DEPTH) return undefined
  const folder = entityOf(s, 'folder', hostId, at)
  if (folder?.owner && folder.owner !== USER_OWNER) return folder
  return ownedAbove(s, hostId, folder?.parentId, depth + 1)
}

function folderOfThread(s: EntityState, hostId: string, threadId: string): Folder | undefined {
  const keyed = Object.entries(s.byKind.folder).find(
    ([key, { data }]) =>
      data.forThread === threadId && !data.detached && key === entityKey(hostId, data.id),
  )
  return keyed?.[1].data ?? ownedAbove(s, hostId, entityOf(s, 'thread', hostId, threadId)?.folderId)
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
