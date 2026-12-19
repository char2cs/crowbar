'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-link-element.tsx
import { LinkElement } from '@/components/ui/link/link-element'
import { ChatAttachmentFileCard } from './chat-attachment-file-card'
import { cardTarget, fileLinkFor, useChatWorkspace } from './chat-link-target'
=======
import { LinkElement } from '@/components/ui/link/link-element'
import { ChatAttachmentFileCard } from '@/features/agent/composer/plate/attachments/file/chat-attachment-file-card'
import { cardTarget, fileLinkFor, useChatWorkspace } from '@/features/agent/composer/plate/attachments/link/chat-link-target'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/link/chat-link-element.tsx

export function ChatLinkElement(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <LinkElement {...props} fileLink={fileLinkFor(wsId, props.element.url)} />
  return <ChatAttachmentFileCard {...props} {...card} />
}
