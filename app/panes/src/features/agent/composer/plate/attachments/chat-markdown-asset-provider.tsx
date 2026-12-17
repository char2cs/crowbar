import { useState, type ReactNode } from 'react'
import { MarkdownAssetContext } from '@/features/editor/markdown/plate/markdown-asset'
import { useHostResolved } from '@/lib/host-resolve'
import { LinkWorkspaceContext } from '@/lib/markdown-link'
import { chatMarkdownAssetInfo } from './chat-asset-resolver'

interface ChatMarkdownAssetProviderProps {
  wsId: string
  children: ReactNode
}

export function ChatMarkdownAssetProvider({ wsId, children }: ChatMarkdownAssetProviderProps) {
  const hostResolved = useHostResolved({ wsId })
  const [scope, setScope] = useState({ wsId, hostResolved, value: chatMarkdownAssetInfo(wsId) })
  const stale = scope.wsId !== wsId || scope.hostResolved !== hostResolved
  const value = stale ? chatMarkdownAssetInfo(wsId) : scope.value
  if (stale) setScope({ wsId, hostResolved, value })
  return (
    <MarkdownAssetContext.Provider value={value}>
      <LinkWorkspaceContext value={wsId}>{children}</LinkWorkspaceContext>
    </MarkdownAssetContext.Provider>
  )
}
