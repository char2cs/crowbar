'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'
import { LinkElement } from '@/components/ui/link/link-element'
import { ChatAttachmentFileCard } from '@/features/agent/composer/plate/attachments/file/chat-attachment-file-card'
import {
  cardTarget,
  fileLinkFor,
  useChatWorkspace,
} from '@/features/agent/composer/plate/attachments/link/chat-link-target'

export function ChatLinkElement(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <LinkElement {...props} fileLink={fileLinkFor(wsId, props.element.url)} />
  return <ChatAttachmentFileCard {...props} {...card} />
}
