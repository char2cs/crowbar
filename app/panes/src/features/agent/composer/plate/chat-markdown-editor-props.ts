import type { CSSProperties, KeyboardEvent, Ref } from 'react'
import type { CaretEdges } from '@/features/agent/composer/plate/caret-edges'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/composer-shape'

interface ShapeChangeHandler {
  (shape: ComposerShape, edited: boolean): void
}

export interface ChatMarkdownEditorProps {
  wsId?: string
  chatId?: string
  onAttachFiles?(files: File[]): void
  placeholder: string
  ariaLabel: string
  onShapeChange: ShapeChangeHandler
  onKeyDown(
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: ChatMarkdownEditorHandle['getMarkdown'],
    caret: CaretEdges,
    shape: ComposerShape,
  ): void
  onHeightChange?(height: number): void
  autoFocus?: boolean
  locked?: boolean
  expanded?: boolean
  controls?: string
  className?: string
  style?: CSSProperties
  ref?: Ref<ChatMarkdownEditorHandle>
  persistAs?: string
  document?: boolean
}
