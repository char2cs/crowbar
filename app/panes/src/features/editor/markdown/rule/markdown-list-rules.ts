import type { SerializeMdOptions } from '@platejs/markdown'

type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]

const LOSES_TEXT_AS_ITEM_LEAD = /^(code|math|table)$/

interface Mdast {
  type: string
  children?: Mdast[]
  data?: { inline: boolean }
}

function leadWithParagraph(children: Mdast[]): Mdast[] {
  const [lead, ...rest] = children
  if (lead?.type === 'html') {
    const inline = { ...lead, data: { inline: true } }
    return [{ type: 'paragraph', children: [inline] }, ...rest]
  }
  if (!LOSES_TEXT_AS_ITEM_LEAD.test(lead?.type ?? '')) return children
  return [{ type: 'paragraph', children: [] }, ...children]
}

function keepItemBlocks(node: Mdast): Mdast {
  if (!node.children) return node
  const children = node.children.map(keepItemBlocks)
  if (node.type !== 'listItem') return { ...node, children }
  return { ...node, children: leadWithParagraph(children) }
}

export function remarkListItemBlocks(this: ThisParameterType<RemarkPlugin>) {
  const reader = this as unknown as { parser?: (...args: unknown[]) => Mdast }
  const parse = reader.parser
  if (parse) reader.parser = (...args) => keepItemBlocks(parse(...args))
}
