'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'
import {
  captionToAlt,
  useResolvedImageSrc,
  type MarkdownImageNode,
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-markdown-image-element-static.tsx
} from '@/features/editor/markdown/plate/asset/markdown-image-node'
import { ZoomableChatImage } from './zoomable-chat-image'
=======
} from '@/features/editor/markdown/plate/asset/markdown-image-node'
import { ZoomableChatImage } from '@/features/agent/composer/plate/attachments/image/zoomable-chat-image'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/image/chat-markdown-image-element-static.tsx

export function ChatMarkdownImageElementStatic(props: PlateElementProps) {
  const element = props.element as unknown as MarkdownImageNode
  const url = element.url ?? ''
  const alt = captionToAlt(element.caption)
  const resolvedSrc = useResolvedImageSrc(url)

  return (
    <PlateElement {...props} className="inline-block">
      <span contentEditable={false}>
        <ZoomableChatImage src={resolvedSrc} alt={alt} />
      </span>
      {props.children}
    </PlateElement>
  )
}
