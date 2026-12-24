import type { SerializeMdOptions } from '@platejs/markdown'

type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]
type Parser = (...args: unknown[]) => Mdast

const LOSES_TEXT_AS_ITEM_LEAD = /^(code|math|table)$/
const HAS_NO_ITEM_FORM = /^(heading|blockquote|list|thematicBreak|footnoteDefinition|definition)$/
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
  if (node.type === 'list') return true
  if (holdsImage(node)) return false
  if (index > 0) return node.type !== HTML
  return !LOSES_TEXT_AS_ITEM_LEAD.test(node.type)
}

const isNextLine = (before: Mdast, after: Mdast) =>
  after.position?.start.line === (before.position?.end.line ?? 0) + 1

function joinTightHtml(blocks: Mdast[], next: Mdast): Mdast[] {
  const last = blocks.at(-1)
  const tight = last?.type === PARAGRAPH && next.type === HTML && isNextLine(last, next)
  if (!last || !tight) return [...blocks, next]
  const html = { ...next, data: { inline: true, ownLine: true } }
  const children = [...(last.children ?? []), { type: 'text', value: '\n' }, html]
  return [...blocks.slice(0, -1), { ...last, children, position: next.position && last.position }]
}

function numberedTask(item: Mdast): Mdast {
  const [lead, ...rest] = item.children ?? []
  if (typeof item.checked !== 'boolean' || lead?.type !== PARAGRAPH) return item
  const box = { type: HTML, value: item.checked ? '[x]' : '[ ]', data: IN_LINE }
  const children = [box, { type: 'text', value: ' ' }, ...(lead.children ?? [])]
  return { ...item, checked: null, children: [{ ...lead, children }, ...rest] }
}

function keepItemSource(node: Mdast, text: string): Mdast {
  if (!node.children) return node
  const kept = node.children.map((child) => keepItemSource(child, text))
  if (node.ordered) return { ...node, children: kept.map(numberedTask) }
  if (node.type !== 'listItem') return { ...node, children: kept }
  const children = kept.reduce(joinTightHtml, [])
  if (children.every(fitsItem)) return { ...node, children }
  const end = children.length - [...children].reverse().findIndex((child) => child.type !== 'list')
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
