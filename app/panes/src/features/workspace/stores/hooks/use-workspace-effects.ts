import { useThreadPending } from '@/features/agent/pane/frame/use-thread-lifecycle'
import { useKeyListed, useResolvedHost } from '@/lib/host/host-resolve'
import { useWorkspaceFileTree } from './use-workspace-file-tree'

interface WorkspaceEffectsOptions {
  wsId: string
  active: boolean
}

export function useWorkspaceEffects({ wsId, active }: WorkspaceEffectsOptions) {
  const listed = useKeyListed(wsId)
  const pending = useThreadPending(useResolvedHost({ wsId }) ?? '', wsId)
  const chatScopeReady = listed && !pending
  useWorkspaceFileTree({ wsId, active, chatScopeReady })
}
