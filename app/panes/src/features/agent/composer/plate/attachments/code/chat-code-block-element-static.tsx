'use client'

import type { TCodeBlockElement } from 'platejs'
import { PlateElement, type PlateElementProps } from 'platejs/react'
import {
  renderDiagram,
  useCodeBlockPreview,
  useDiagramTarget,
} from '@/features/agent/composer/plate/attachments/code/chat-code-block-node'

export function ChatCodeBlockElementStatic(props: PlateElementProps<TCodeBlockElement>) {
  const diagram = useDiagramTarget(props)
  const { codeBody, preview } = useCodeBlockPreview(props)
  if (diagram) return renderDiagram(props, diagram)

  return (
    <PlateElement {...props} className="my-2">
      {preview ? (
        <div className="chat-attachment-block inline-block">
          <div contentEditable={false} className="select-none">
            {preview}
          </div>
          <div className="hidden">{codeBody}</div>
        </div>
      ) : (
        codeBody
      )}
    </PlateElement>
  )
}
