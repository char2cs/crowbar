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
  children?: Mdast[]
  data?: { inline: boolean; preview?: string }
  position?: { start: { offset: number; column: number }; end: { offset: number } }
}

function sourceOf(node: Mdast, text: string, from = node.position): string {
  if (!node.position || !from) return ''
  const { start, end } = node.position
  const indent = new RegExp(`\\n[ \\t>]{0,${start.column - 1}}`, 'g')
  return text.slice(from.start.offset, end.offset).replace(indent, '\n')
}

const asSource = (node: Mdast, text: string, inline: boolean, from = node.position): Mdast => ({
  type: 'html',
  value: sourceOf(node, text, from),
  data: { inline },
})

const asItemText = (html: Mdast): Mdast => ({ type: 'paragraph', children: [html] })

function leadWithParagraph(children: Mdast[], text: string): Mdast[] {
  const [lead, ...rest] = children
  if (!lead) return children
  if (lead.type === 'html') return [asItemText({ ...lead, data: { inline: true } }), ...rest]
  if (HAS_NO_ITEM_FORM.test(lead.type)) return [asItemText(asSource(lead, text, true)), ...rest]
  if (!LOSES_TEXT_AS_ITEM_LEAD.test(lead.type)) return children
  return [{ type: 'paragraph', children: [] }, ...children]
}

function keepItemBlocks(node: Mdast, text: string, inline: boolean): Mdast {
  if (UNSHOWN.test(node.type)) return asSource(node, text, inline)
  if (!node.children) return node
  const holdsText = /^(paragraph|heading|tableCell)$/.test(node.type) || inline
  const source = node.type === 'listItem' ? leadWithParagraph(node.children, text) : node.children
  return { ...node, children: source.map((child) => keepItemBlocks(child, text, holdsText)) }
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

const fitsItem = (node: Mdast, index: number): boolean =>
  !holdsImage(node) && !(index === 0 && LOSES_TEXT_AS_ITEM_LEAD.test(node.type))

function keepItemSource(node: Mdast, text: string): Mdast {
  if (!node.children) return node
  const children = node.children.map((child) => keepItemSource(child, text))
  const end = children.length - [...children].reverse().findIndex((child) => child.type !== 'list')
  const blocks = children.slice(0, end)
  const fits = blocks.every((child, index) => child.type === 'list' || fitsItem(child, index))
  if (node.type !== 'listItem' || fits) return { ...node, children }
  return { ...node, children: [asItemText(shownSource(blocks, text)), ...children.slice(end)] }
}

function shownSource(blocks: Mdast[], text: string): Mdast {
  const [lead] = blocks
  const span = lead.position && {
    start: lead.position.start,
    end: (blocks.at(-1)?.position ?? lead.position).end,
  }
  const from = lead.type === 'paragraph' ? lead.children?.[0]?.position : span
  const kept = asSource({ ...lead, position: span }, text, true, from)
  return { ...kept, data: { inline: true, preview: blocks.map(previewOf).join(' ') } }
}

function afterParse(processor: unknown, change: (tree: Mdast, text: string) => Mdast) {
  const reader = processor as { parser?: Parser }
  const parse = reader.parser
  if (parse) reader.parser = (...args) => change(parse(...args), String(args[0]))
}

export function remarkListItemBlocks(this: ThisParameterType<RemarkPlugin>) {
  afterParse(this, (tree, text) => keepItemBlocks(tree, text, false))
}

export function remarkListItemSource(this: ThisParameterType<RemarkPlugin>) {
  afterParse(this, keepItemSource)
}
