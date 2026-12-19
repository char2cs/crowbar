'use client'

import { PlateElement, type PlateElementProps, useComposedRef } from 'platejs/react'
import {
  captionToAlt,
  useResolvedImageSrc,
  type MarkdownImageNode,
} from '@/features/editor/markdown/plate/asset/markdown-image-node'
import { cn } from '@/lib/styling/class-names'
import { useAttachmentDraggable } from '@/features/agent/composer/plate/drag/attachment-drag-handle'
import { AttachmentControls } from '@/features/agent/composer/plate/drag/attachment-controls'
import { AttachmentDropLine } from '@/features/agent/composer/plate/drag/attachment-drop-line'
import { ZoomableChatImage } from '@/features/agent/composer/plate/attachments/image/zoomable-chat-image'

export function ChatMarkdownImageElement(props: PlateElementProps) {
  const element = props.element as unknown as MarkdownImageNode
  const url = element.url ?? ''
  const alt = captionToAlt(element.caption)
  const resolvedSrc = useResolvedImageSrc(url)
  const { isDragging, nodeRef, handleProps, dropLine, remove } = useAttachmentDraggable(
    props.element,
  )

  return (
    <PlateElement
      {...props}
      ref={useComposedRef(props.ref, nodeRef)}
      className={cn('group/attachment relative inline-block', isDragging && 'opacity-50')}
    >
      <AttachmentControls handleProps={handleProps} onDelete={remove} />
      <AttachmentDropLine line={dropLine} />
      <span contentEditable={false}>
        <ZoomableChatImage src={resolvedSrc} alt={alt} />
      </span>
      {props.children}
    </PlateElement>
  )
}
