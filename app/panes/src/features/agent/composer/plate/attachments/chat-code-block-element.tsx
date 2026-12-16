'use client'

import { useCallback, type ReactNode } from 'react'
import { type TCodeBlockElement, PathApi } from 'platejs'
import {
  PlateElement,
  type PlateEditor,
  type PlateElementProps,
  useComposedRef,
  useEditorRef,
} from 'platejs/react'
import { cn } from '@/lib/utils'
import { useRedecorateWhenGrammarReady } from '@/components/editor/plugins/use-redecorate-when-grammar-ready'
import {
  AttachmentControls,
  AttachmentDropLine,
  useAttachmentDraggable,
} from '@/features/agent/composer/plate/attachment-drag-handle'
import {
  excalidrawSceneFromCodeBlock,
  renderDiagram,
  resolveCodeBlockPreview,
  useDiagramTarget,
} from './chat-code-block-node'

function removeFollowingImage(editor: PlateEditor, path: number[]) {
  const nextPath = PathApi.next(path)
  const next = editor.api.node(nextPath)?.[0] as { type?: string } | undefined
  if (next?.type === 'img') editor.tf.removeNodes({ at: nextPath })
}

function removeExcalidrawAttachment(editor: PlateEditor, element: TCodeBlockElement) {
  const path = editor.api.findPath(element)
  if (!path) return
  const hasScene = excalidrawSceneFromCodeBlock(element) !== null
  editor.tf.withoutNormalizing(() => {
    if (hasScene) removeFollowingImage(editor, path)
    editor.tf.removeNodes({ at: path })
  })
}

function DraggableAttachmentBlock({
  preview,
  codeBody,
  ...props
}: PlateElementProps<TCodeBlockElement> & { preview: ReactNode; codeBody: ReactNode }) {
  const editor = useEditorRef()
  const { isDragging, nodeRef, handleProps, dropLine, remove } = useAttachmentDraggable(
    props.element,
  )
  const removeAttachment = useCallback(() => {
    if (excalidrawSceneFromCodeBlock(props.element))
      return removeExcalidrawAttachment(editor, props.element)
    remove()
  }, [editor, props.element, remove])

  return (
    <PlateElement
      {...props}
      ref={useComposedRef(props.ref, nodeRef)}
      className={cn('relative my-2', isDragging && 'opacity-50')}
    >
      <AttachmentDropLine line={dropLine} />
      <div contentEditable={false} className="group/attachment relative inline-block select-none">
        <AttachmentControls handleProps={handleProps} onDelete={removeAttachment} />
        {preview}
      </div>
      <div className="hidden">{codeBody}</div>
    </PlateElement>
  )
}

export function ChatCodeBlockElement(props: PlateElementProps<TCodeBlockElement>) {
  useRedecorateWhenGrammarReady(props.editor, props.element)
  const diagram = useDiagramTarget(props)
  if (diagram) return renderDiagram(props, diagram)
  const { codeBody, preview } = resolveCodeBlockPreview(props)

  if (!preview) {
    return (
      <PlateElement {...props} className="my-2">
        {codeBody}
      </PlateElement>
    )
  }

  return <DraggableAttachmentBlock {...props} preview={preview} codeBody={codeBody} />
}
