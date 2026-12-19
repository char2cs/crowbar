'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-link-element-static.tsx
import { LinkElement } from '@/components/ui/link/link-element'
import { cardTarget, fileLinkFor, useChatWorkspace } from './chat-link-target'
import { FileCardAnchor } from './file-card-anchor'
=======
import { LinkElement } from '@/components/ui/link/link-element'
import { cardTarget, fileLinkFor, useChatWorkspace } from '@/features/agent/composer/plate/attachments/link/chat-link-target'
import { FileCardAnchor } from '@/features/agent/composer/plate/attachments/file/file-card-anchor'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/link/chat-link-element-static.tsx

export function ChatLinkElementStatic(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <LinkElement {...props} fileLink={fileLinkFor(wsId, props.element.url)} />
  return <FileCardAnchor {...props} {...card} />
}
