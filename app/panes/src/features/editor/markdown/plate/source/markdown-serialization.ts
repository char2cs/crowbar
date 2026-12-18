import type { Value } from 'platejs'
import { createMarkdownCodec } from './markdown-codec'
import type { ParsedMarkdown } from '@/features/editor/markdown/plate/source/parsed-markdown'
import type { MarkdownSource } from './markdown-source'
import { markdownPlugins } from '../rule/markdown-plugins'

const codec = createMarkdownCodec(markdownPlugins)

export function parseMarkdown(md: string): ParsedMarkdown {
  return codec.parse(md)
}

export function plateValueToMarkdown(value: Value, source?: MarkdownSource): string {
  return codec.toMarkdown(value, source)
}
