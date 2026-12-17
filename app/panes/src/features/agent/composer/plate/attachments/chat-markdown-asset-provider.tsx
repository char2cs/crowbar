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
  // eslint-disable-next-line react-hooks/exhaustive-deps -- hostResolved only re-keys the value so consumers re-resolve
  const value = useMemo(() => chatMarkdownAssetInfo(wsId), [wsId, hostResolved])
  return (
    <MarkdownAssetContext.Provider value={value}>
      <LinkWorkspaceContext value={wsId}>{children}</LinkWorkspaceContext>
    </MarkdownAssetContext.Provider>
  )
}
