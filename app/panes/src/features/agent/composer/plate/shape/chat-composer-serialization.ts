import type { Value } from 'platejs'
import { remarkLongParagraph } from '@/features/agent/transcript/plate/remark-long-paragraph'
import { createMarkdownCodec } from '@/features/editor/markdown/source/markdown-codec'
import {
  CHAT_REMARK_PLUGINS,
  chatComposerPlugins,
} from '@/features/agent/composer/plate/editor/chat-composer-plugins'

const codec = createMarkdownCodec(chatComposerPlugins)
const readingCodec = createMarkdownCodec(chatComposerPlugins, [
  ...CHAT_REMARK_PLUGINS,
  remarkLongParagraph,
])

export function chatMarkdownToValue(md: string): Value {
  return codec.toValue(md)
}

export function chatMarkdownToReading(md: string): Value {
  return readingCodec.toValue(md)
}

type Node = { type?: string; text?: string; code?: boolean; children?: Node[] }

const VERBATIM = ['code_block', 'code_line']

function clone(node: Node): Node {
  return node.children ? { ...node, children: node.children.map(clone) } : { ...node }
}

function leavesOf(nodes: Node[]): Node[] {
  return nodes.flatMap((node) => {
    if (typeof node.text === 'string') return [node]
    return node.children ? leavesOf(node.children) : []
  })
}

function trimLineEdges(node: Node): Node {
  if (node.type && VERBATIM.includes(node.type)) return node
  const children = node.children
  if (!children) return node
  if (!children.some((child) => typeof child.text === 'string')) {
    return { ...node, children: children.map(trimLineEdges) }
  }
  const copied = children.map(clone)
  const leaves = leavesOf(copied)
  for (const leaf of leaves) {
    if (!leaf.code) leaf.text = leaf.text?.replace(/[ \t]*\n[ \t]*/g, '\n')
  }
  const first = leaves[0]
  const last = leaves.at(-1)
  if (first && !first.code) first.text = first.text?.replace(/^[ \t]+/, '')
  if (last && !last.code) last.text = last.text?.replace(/[ \t]+$/, '')
  return { ...node, children: copied }
}

const ZERO_WIDTH_SPACE = /\u200B/g

export function chatValueToMarkdown(value: Value): string {
  return codec
    .toMarkdown(value.map((node) => trimLineEdges(node as Node)) as Value)
    .replace(ZERO_WIDTH_SPACE, '')
    .trim()
}
