import type { Path, Value } from 'platejs'
import type { LeafDiff } from '@/features/agent/transcript/plate/fresh/leaf-diff'
import type { Node } from '@/features/agent/transcript/plate/message/node'
import type { TextDivergence } from '@/features/agent/transcript/plate/fresh/text-divergence'

const IGNORED_KEYS = ['id', 'listStart']

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null

const isTextNode = (node: Node): node is Node & { text: string } => typeof node.text === 'string'

const comparedKeys = (record: Record<string, unknown>) =>
  Object.keys(record).filter((k) => !IGNORED_KEYS.includes(k))

function arraysEqual(a: unknown, b: unknown): boolean {
  if (!Array.isArray(a) || !Array.isArray(b)) return false
  if (a.length !== b.length) return false
  return a.every((item, i) => nodesEqual(item, b[i]))
}

function recordsEqual(a: Record<string, unknown>, b: Record<string, unknown>): boolean {
  const keysA = comparedKeys(a)
  const keysB = comparedKeys(b)
  if (keysA.length !== keysB.length) return false
  return keysA.every((k) => k in b && nodesEqual(a[k], b[k]))
}

export function nodesEqual(a: unknown, b: unknown): boolean {
  if (a === b) return true
  if (!isRecord(a) || !isRecord(b)) return false
  if (Array.isArray(a) || Array.isArray(b)) return arraysEqual(a, b)
  return recordsEqual(a, b)
}

export function markKeys(node: Node): string[] {
  return comparedKeys(node).filter((k) => k !== 'children' && k !== 'text')
}

export function ownPropsEqual(a: Node, b: Node): boolean {
  const keysA = markKeys(a)
  const keysB = markKeys(b)
  if (keysA.length !== keysB.length) return false
  return keysA.every((k) => nodesEqual(a[k], b[k]))
}

export function leafDivergences(prev: Node, next: Node, path: Path, out: LeafDiff[]): boolean {
  const prevIsText = isTextNode(prev)
  const nextIsText = isTextNode(next)
  if (prevIsText !== nextIsText) return false
  if (prevIsText && nextIsText) {
    if (prev.text !== next.text || !ownPropsEqual(prev, next)) out.push({ path, prev, next })
    return true
  }
  if (!ownPropsEqual(prev, next)) return false
  const prevChildren = prev.children ?? []
  const nextChildren = next.children ?? []
  if (prevChildren.length !== nextChildren.length) return false
  return prevChildren.every((child, i) =>
    leafDivergences(child, nextChildren[i], [...path, i], out),
  )
}

export function lastLeaf(node: Node): Node {
  if (isTextNode(node)) return node
  const children = node.children ?? []
  return lastLeaf(children[children.length - 1] ?? {})
}

export function flattenText(node: Node): string {
  if (isTextNode(node)) return node.text
  return (node.children ?? []).map(flattenText).join('')
}

export function matchingLength(count: number, holds: (index: number) => boolean): number {
  let lastMatch = -1
  while (lastMatch + 1 < count && holds(lastMatch + 1)) lastMatch++
  return lastMatch + 1
}

export function commonPrefixLength(a: string, b: string): number {
  return matchingLength(Math.min(a.length, b.length), (i) => a[i] === b[i])
}

export function commonSuffixLength(a: string, b: string): number {
  return matchingLength(
    Math.min(a.length, b.length),
    (i) => a[a.length - 1 - i] === b[b.length - 1 - i],
  )
}

export function stableBlockCount(prev: Value, next: Value): number {
  return matchingLength(Math.min(prev.length, next.length), (i) => nodesEqual(prev[i], next[i]))
}

function textDivergence(prev: Node & { text: string }, next: Node & { text: string }) {
  const keep = commonPrefixLength(prev.text, next.text)
  return { keep, replacement: next.text.slice(keep) }
}

function childrenDivergence(prev: Node, next: Node): TextDivergence | null {
  const prevChildren = prev.children ?? []
  const nextChildren = next.children ?? []
  if (prevChildren.length !== nextChildren.length) return null
  const changedAt = prevChildren.findIndex((child, i) => !nodesEqual(child, nextChildren[i]))
  if (changedAt === -1) return { keep: (lastLeaf(prev).text as string).length, replacement: '' }
  if (changedAt !== prevChildren.length - 1) return null
  return trailingTextDivergence(prevChildren[changedAt], nextChildren[changedAt])
}

export function trailingTextDivergence(prev: Node, next: Node): TextDivergence | null {
  const prevIsText = isTextNode(prev)
  const nextIsText = isTextNode(next)
  if (prevIsText !== nextIsText) return null
  if (!ownPropsEqual(prev, next)) return null
  if (prevIsText && nextIsText) return textDivergence(prev, next)
  return childrenDivergence(prev, next)
}
