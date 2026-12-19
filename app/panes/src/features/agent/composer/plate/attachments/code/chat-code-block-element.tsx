'use client'

import type { ReactNode } from 'react'
import type { TCodeBlockElement } from 'platejs'
import { PlateElement, type PlateElementProps, useComposedRef } from 'platejs/react'
import { cn } from '@/lib/styling/class-names'
import { useRedecorateWhenGrammarReady } from '@/components/editor/plugins/code-block/use-redecorate-when-grammar-ready'
import { useAttachmentDraggable } from '@/features/agent/composer/plate/drag/attachment-drag-handle'
import { AttachmentControls } from '@/features/agent/composer/plate/drag/attachment-controls'
import { AttachmentDropLine } from '@/features/agent/composer/plate/drag/attachment-drop-line'
import {
  renderDiagram,
  useCodeBlockPreview,
  useDiagramTarget,
} from '@/features/agent/composer/plate/attachments/code/chat-code-block-node'

function DraggableAttachmentBlock({
  preview,
  codeBody,
  ...props
}: PlateElementProps<TCodeBlockElement> & { preview: ReactNode; codeBody: ReactNode }) {
  const { isDragging, nodeRef, handleProps, dropLine, remove } = useAttachmentDraggable(
    props.element,
  )

  return (
    <PlateElement
      {...props}
      ref={useComposedRef(props.ref, nodeRef)}
      className={cn('relative my-2', isDragging && 'opacity-50')}
    >
      <AttachmentDropLine line={dropLine} />
      <div contentEditable={false} className="group/attachment relative inline-block select-none">
        <AttachmentControls handleProps={handleProps} onDelete={remove} />
        {preview}
      </div>
      <div className="hidden">{codeBody}</div>
    </PlateElement>
  )
}

export function ChatCodeBlockElement(props: PlateElementProps<TCodeBlockElement>) {
  useRedecorateWhenGrammarReady(props.editor, props.element)
  const diagram = useDiagramTarget(props)
  const { codeBody, preview } = useCodeBlockPreview(props)
  if (diagram) return renderDiagram(props, diagram)

  if (!preview) {
    return (
      <PlateElement {...props} className="my-2">
        {codeBody}
      </PlateElement>
    )
  }

  return <DraggableAttachmentBlock {...props} preview={preview} codeBody={codeBody} />
}
