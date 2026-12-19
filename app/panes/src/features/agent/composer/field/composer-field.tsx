import type { CSSProperties, KeyboardEvent, Ref } from 'react'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'
import { COMPOSER_LINE_HEIGHT } from '@/features/agent/composer/handle/handle-geometry'

interface ComposerFieldProps {
  wsId: string
  chatId: string
  placement: 'document' | 'dock'
  placeholder: string
  locked?: boolean
  expanded: boolean
  controls?: string
  onShapeChange: (shape: ComposerShape, origin: ShapeOrigin) => void
  onKeyDown: (
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: () => string,
    caret: CaretEdges,
    shape: ComposerShape,
  ) => void
  onHeightChange: (height: number) => void
  ref?: Ref<ChatMarkdownEditorHandle>
}

const DOCK_STYLE = { minHeight: COMPOSER_LINE_HEIGHT } satisfies CSSProperties

export function ComposerField({
  wsId,
  chatId,
  placement,
  placeholder,
  locked,
  expanded,
  controls,
  onShapeChange,
  onKeyDown,
  onHeightChange,
  ref,
}: ComposerFieldProps) {
  const document = placement === 'document'
  return (
    <ChatMarkdownEditor
      ref={ref}
      wsId={wsId}
      chatId={chatId}
      persistAs={chatId}
      document={document}
      placeholder={placeholder}
      ariaLabel={document ? 'Describe the change' : 'Message the agent'}
      locked={locked}
      expanded={expanded}
      controls={controls}
      onShapeChange={onShapeChange}
      onKeyDown={onKeyDown}
      onHeightChange={onHeightChange}
      className={document ? 'blk' : undefined}
      style={document ? undefined : DOCK_STYLE}
    />
  )
}
