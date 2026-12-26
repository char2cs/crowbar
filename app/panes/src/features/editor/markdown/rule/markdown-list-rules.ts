import type { SerializeMdOptions } from '@platejs/markdown'

type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]
type Parser = (...args: unknown[]) => Mdast

const LOSES_TEXT_AS_ITEM_LEAD = /^(code|math|table)$/
const HAS_NO_ITEM_FORM = /^(heading|blockquote|list|thematicBreak|footnoteDefinition|definition)$/
const OPENS_A_BLOCK = /^(#{1,6}(\s|$)|[-+*](\s|$)|\d+[.)](\s|$)|>|```|~~~|\||(-{3}|\*{3}|_{3}))/
const EMPTY_BOX = /^\[[ xX]\]$/
const UNSHOWN = /^(definition|linkReference|imageReference)$/

interface Mdast {
  type: string
  value?: string
  url?: string
  alt?: string
  ordered?: boolean
  checked?: boolean | null
  children?: Mdast[]
  data?: { inline: boolean; preview?: string; ownLine?: boolean }
  position?: {
    start: { offset: number; column: number; line: number }
    end: { offset: number; line: number }
  }
}

const HTML = 'html'
const PARAGRAPH = 'paragraph'
const LIST = 'list'
const TEXT = 'text'
const IN_LINE = { inline: true }
const AS_BLOCK = { inline: false }

function sourceOf(node: Mdast, text: string, from = node.position): string {
  if (!node.position || !from) return ''
  const { start, end } = node.position
  const indent = new RegExp(`\\n[ \\t>]{0,${start.column - 1}}`, 'g')
  return text.slice(from.start.offset, end.offset).replace(indent, '\n')
}

const asSource = (node: Mdast, text: string, data = IN_LINE, from = node.position): Mdast => ({
  type: HTML,
  value: sourceOf(node, text, from),
  data,
})

const asItemText = (html: Mdast): Mdast => ({ type: PARAGRAPH, children: [html] })

function leadWithParagraph(children: Mdast[], text: string): Mdast[] {
  const [lead, ...rest] = children
  if (!lead) return children
  if (lead.type === HTML) return [asItemText({ ...lead, data: IN_LINE }), ...rest]
  if (HAS_NO_ITEM_FORM.test(lead.type)) return [asItemText(asSource(lead, text)), ...rest]
  if (!LOSES_TEXT_AS_ITEM_LEAD.test(lead.type)) return children
  return [{ type: PARAGRAPH, children: [] }, ...children]
}

function keepItemBlocks(node: Mdast, text: string, place = AS_BLOCK): Mdast {
  if (UNSHOWN.test(node.type)) return asSource(node, text, place)
  if (!node.children) return node
  const holdsText = /^(paragraph|heading|tableCell)$/.test(node.type) || place.inline
  const inner = holdsText ? IN_LINE : AS_BLOCK
  const source = node.type === 'listItem' ? leadWithParagraph(node.children, text) : node.children
  return { ...node, children: source.map((child) => keepItemBlocks(child, text, inner)) }
}

const escaped = (value: string) => value.replace(/[&<>"]/g, (char) => `&#${char.charCodeAt(0)};`)

function previewOf(node: Mdast): string {
  if (node.type === 'image') {
    return `<img src="${escaped(node.url ?? '')}" alt="${escaped(node.alt ?? '')}">`
  }
  if (node.type === 'code') return `<pre><code>${escaped(node.value ?? '')}</code></pre>`
  return node.children?.map(previewOf).join('') ?? escaped(node.value ?? '')
}

const holdsImage = (node: Mdast): boolean =>
  node.type === 'image' || (node.children ?? []).some(holdsImage)

const fitsItem = (node: Mdast, index: number): boolean => {
  if (node.type === LIST) return true
  if (index > 0 || holdsImage(node)) return false
  return !LOSES_TEXT_AS_ITEM_LEAD.test(node.type)
}

function followingLines(next: Mdast, text: string): Mdast[] {
  const [first] = next.children ?? []
  const opens = first?.type === TEXT && OPENS_A_BLOCK.test(first.value ?? '')
  const asText = next.type === PARAGRAPH && !opens
  if (asText) return next.children ?? []
  const data = { inline: true, ownLine: true, preview: previewOf(next) }
  return [asSource(next, text, data)]
}

function joinToLead(blocks: Mdast[], next: Mdast, text: string): Mdast[] {
  const [lead, ...others] = blocks
  const joins = lead?.type === PARAGRAPH && others.length === 0 && next.type !== LIST
  if (!joins) return [...blocks, next]
  const gap = '\n'.repeat((next.position?.start.line ?? 0) - (lead.position?.end.line ?? 0))
  const children = [...(lead.children ?? []), { type: TEXT, value: gap }]
  const position = lead.position &&
    next.position && { start: lead.position.start, end: next.position.end }
  return [{ ...lead, position, children: [...children, ...followingLines(next, text)] }]
}

function numberedTask(item: Mdast): Mdast {
  const [lead, ...rest] = item.children ?? []
  if (typeof item.checked !== 'boolean' || lead?.type !== PARAGRAPH) return item
  const box = { type: HTML, value: item.checked ? '[x]' : '[ ]', data: IN_LINE }
  const children = [box, { type: TEXT, value: ' ' }, ...(lead.children ?? [])]
  return { ...item, checked: null, children: [{ ...lead, children }, ...rest] }
}

function keepEmptyBox(node: Mdast): Mdast {
  const [only, ...others] = node.children ?? []
  const bare = node.type === PARAGRAPH && others.length === 0 && EMPTY_BOX.test(only?.value ?? '')
  if (!bare) return node
  return { ...node, children: [{ ...only, type: HTML, data: IN_LINE }] }
}

function keepItemSource(node: Mdast, text: string): Mdast {
  if (!node.children) return node
  const kept = node.children.map((child) => keepItemSource(child, text))
  if (node.ordered) return { ...node, children: kept.map(numberedTask) }
  if (node.type !== 'listItem') return { ...node, children: kept }
  const children = kept
    .map(keepEmptyBox)
    .reduce<Mdast[]>((blocks, next) => joinToLead(blocks, next, text), [])
  if (children.every(fitsItem)) return { ...node, children }
  const end = children.length - [...children].reverse().findIndex((child) => child.type !== LIST)
  const source = shownSource(children.slice(0, end), text)
  return { ...node, children: [asItemText(source), ...children.slice(end)] }
}

function shownSource(blocks: Mdast[], text: string): Mdast {
  const [lead] = blocks
  const span = lead.position && {
    start: lead.position.start,
    end: (blocks.at(-1)?.position ?? lead.position).end,
  }
  const from = lead.type === PARAGRAPH ? lead.children?.[0]?.position : span
  const kept = asSource({ ...lead, position: span }, text, IN_LINE, from)
  return { ...kept, data: { inline: true, preview: blocks.map(previewOf).join(' ') } }
}

function afterParse(processor: unknown, change: (tree: Mdast, text: string) => Mdast) {
  const reader = processor as { parser?: Parser }
  const parse = reader.parser
  if (parse) reader.parser = (...args) => change(parse(...args), String(args[0]))
}

export function remarkListItemBlocks(this: ThisParameterType<RemarkPlugin>) {
  afterParse(this, keepItemBlocks)
}

export function remarkListItemSource(this: ThisParameterType<RemarkPlugin>) {
  afterParse(this, keepItemSource)
}
