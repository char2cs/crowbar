'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'
import { LinkElement } from '@/components/ui/link/link-element'
import { ThreadMention } from '@/features/agent/composer/plate/attachments/link/thread-mention'
import { threadOfUrl } from '@/features/agent/composer/plate/attachments/link/thread-ref'
import {
  cardTarget,
  fileLinkFor,
  useChatWorkspace,
} from '@/features/agent/composer/plate/attachments/link/chat-link-target'
import { FileCardAnchor } from '@/features/agent/composer/plate/attachments/file/file-card-anchor'

export function ChatLinkElementStatic(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const threadId = threadOfUrl(props.element.url)
  if (threadId && wsId !== null) return <ThreadMention {...props} {...{ threadId, wsId }} />
  const card = cardTarget(props.element, wsId)
  if (!card) return <LinkElement {...props} fileLink={fileLinkFor(wsId, props.element.url)} />
  return <FileCardAnchor {...props} {...card} />
}
