'use client'

import { PlateElement, type PlateElementProps } from 'platejs/react'
import {
  captionToAlt,
  useResolvedImageSrc,
  type MarkdownImageNode,
} from '@/features/editor/markdown/plate/asset/markdown-image-node'
import { ZoomableChatImage } from '@/features/agent/composer/plate/attachments/image/zoomable-chat-image'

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
