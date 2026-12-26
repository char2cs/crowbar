'use client'

import { useComposedRef } from 'platejs/react'
import { AttachmentControls } from '@/features/agent/composer/plate/drag/attachment-controls'
import { useAttachmentDraggable } from '@/features/agent/composer/plate/drag/attachment-drag-handle'
import { AttachmentDropLine } from '@/features/agent/composer/plate/drag/attachment-drop-line'
import { FileCardAnchor } from '@/features/agent/composer/plate/attachments/file/file-card-anchor'
import type { FileCardProps } from '@/features/agent/composer/plate/attachments/file/file-card-props'

export function ChatAttachmentFileCard(props: FileCardProps) {
  const { isDragging, nodeRef, handleProps, dropLine, remove } = useAttachmentDraggable(
    props.element,
  )
  return (
    <span className="group/attachment relative inline-flex align-middle">
      <AttachmentControls handleProps={handleProps} onDelete={remove} />
      <AttachmentDropLine line={dropLine} />
      <FileCardAnchor
        {...props}
        ref={useComposedRef(props.ref, nodeRef)}
        editable
        className={isDragging ? 'opacity-50' : undefined}
      />
    </span>
  )
}
