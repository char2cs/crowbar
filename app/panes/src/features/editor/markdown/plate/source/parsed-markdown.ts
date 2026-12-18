import type { Value } from 'platejs'
import type { MarkdownSource } from '@/features/editor/markdown/plate/source/markdown-source'

export interface ParsedMarkdown {
  value: Value
  source: MarkdownSource
}
