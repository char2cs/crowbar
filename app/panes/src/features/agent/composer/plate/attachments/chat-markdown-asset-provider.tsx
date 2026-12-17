import { useMemo, type ReactNode } from 'react'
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
  const scope = useMemo(() => ({ wsId, hostResolved }), [wsId, hostResolved])
  const value = useMemo(() => chatMarkdownAssetInfo(scope), [scope])
  return (
    <MarkdownAssetContext.Provider value={value}>
      <LinkWorkspaceContext value={wsId}>{children}</LinkWorkspaceContext>
    </MarkdownAssetContext.Provider>
  )
}
