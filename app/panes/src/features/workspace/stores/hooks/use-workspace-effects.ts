import { useKeyListed } from '@/lib/host/host-resolve'
import { useWorkspaceFileTree } from './use-workspace-file-tree'

interface WorkspaceEffectsOptions {
  wsId: string
  active: boolean
}

export function useWorkspaceEffects({ wsId, active }: WorkspaceEffectsOptions) {
  const chatScopeReady = useKeyListed(wsId)
  useWorkspaceFileTree({ wsId, active, chatScopeReady })
}
