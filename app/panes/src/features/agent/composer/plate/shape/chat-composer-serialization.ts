import type { Value } from 'platejs'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/chat-composer-serialization.ts
import { createMarkdownCodec } from '@/features/editor/markdown/plate/source/markdown-codec'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
=======
import { createMarkdownCodec } from '@/features/editor/markdown/plate/source/markdown-codec'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/shape/chat-composer-serialization.ts

const codec = createMarkdownCodec(chatComposerPlugins)

export function chatMarkdownToValue(md: string): Value {
  return codec.toValue(md)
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
