import type { CSSProperties, KeyboardEvent, Ref } from 'react'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'

export interface ChatMarkdownEditorProps {
  wsId?: string
  chatId?: string
  onAttachFiles?(files: File[]): void
  placeholder: string
  ariaLabel: string
  onShapeChange(shape: ComposerShape, origin: ShapeOrigin): void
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
