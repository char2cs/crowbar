import type { ThreadRef } from '@/features/agent/composer/plate/attachments/link/thread-ref'

export interface ChatMarkdownEditorHandle {
  insertAttachmentMarkdown(markdown: string): void
  insertPendingImage(objectUrl: string, alt: string): void
  settlePendingImage(objectUrl: string, finalMarkdown: string | null): void
  getMarkdown(): string
  setMarkdown(markdown: string): void
  appendMarkdown(markdown: string): void
  completeMention(mention: string | ThreadRef): void
  insertTrigger(trigger: '@'): void
  startCommand(): void
  completeCommand(text: string): void
  typeIn(text: string): void
  focus(): void
  holdsFocus(): boolean
  clear(): void
}
