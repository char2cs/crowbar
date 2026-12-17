import type { Value } from 'platejs'
import type { MarkdownSource } from '@/features/editor/markdown/plate/markdown-source'

export interface ParsedMarkdown {
  value: Value
  source: MarkdownSource
}
