import { useMemo, type ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-markdown-asset-provider.tsx
import { MarkdownAssetContext } from '@/features/editor/markdown/plate/asset/markdown-asset'
import { useHostResolved } from '@/lib/host/host-resolve'
import { LinkWorkspaceContext } from '@/lib/file/markdown-link'
import { chatMarkdownAssetInfo } from './chat-asset-resolver'
=======
import { MarkdownAssetContext } from '@/features/editor/markdown/plate/asset/markdown-asset'
import { useHostResolved } from '@/lib/host/host-resolve'
import { LinkWorkspaceContext } from '@/lib/file/markdown-link'
import { chatMarkdownAssetInfo } from '@/features/agent/composer/plate/attachments/image/chat-asset-resolver'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider.tsx

interface ChatMarkdownAssetProviderProps {
  wsId: string
  children: ReactNode
}

function ResolvedAssetProvider({ wsId, children }: ChatMarkdownAssetProviderProps) {
  const value = useMemo(() => chatMarkdownAssetInfo(wsId), [wsId])
  return (
    <MarkdownAssetContext.Provider value={value}>
      <LinkWorkspaceContext value={wsId}>{children}</LinkWorkspaceContext>
    </MarkdownAssetContext.Provider>
  )
}

export function ChatMarkdownAssetProvider({ wsId, children }: ChatMarkdownAssetProviderProps) {
  const hostResolved = useHostResolved({ wsId })
  return (
    <ResolvedAssetProvider key={String(hostResolved)} wsId={wsId}>
      {children}
    </ResolvedAssetProvider>
  )
}
