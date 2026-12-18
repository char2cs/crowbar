'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'
import { LinkElement } from '@/components/ui/link/link-element'
import { cardTarget, fileLinkFor, useChatWorkspace } from './chat-link-target'
import { FileCardAnchor } from './file-card-anchor'

export function ChatLinkElementStatic(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <LinkElement {...props} fileLink={fileLinkFor(wsId, props.element.url)} />
  return <FileCardAnchor {...props} {...card} />
}
