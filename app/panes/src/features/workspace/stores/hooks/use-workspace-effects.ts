import { useEffect } from 'react'
import { holdScope } from '@/core/stream/stream'
import { useResolvedHost } from '@/lib/host-resolve'
import { isHomeWorkspace } from '@/lib/workspace-scope-url'
import { useOwningChatId } from '@/lib/workspace-scope'
import { useWorkspaceFileTree } from './use-workspace-file-tree'

interface WorkspaceEffectsOptions {
  wsId: string
  active: boolean
}

export function useWorkspaceEffects({ wsId, active }: WorkspaceEffectsOptions) {
  const owningChatId = useOwningChatId(wsId)
  const homeWorkspace = isHomeWorkspace(wsId)
  const chatScopeReady = homeWorkspace || owningChatId !== null

  const hostId = useResolvedHost({ wsId })
  useEffect(() => (hostId ? holdScope(hostId, `ws:${wsId}`) : undefined), [wsId, hostId])
  useWorkspaceFileTree({ wsId, active, chatScopeReady })
}
