import type { MdRules } from '@platejs/markdown'

const htmlWriter = (tag: string) => (node: { text?: string }) => ({
  type: 'html',
  value: `<${tag}>${node.text ?? ''}</${tag}>`,
})

const htmlMark = (tag: string) => ({ mark: true, serialize: htmlWriter(tag) })

export const markMarkdownRules = {
  highlight: htmlMark('mark'),
  kbd: htmlMark('kbd'),
  subscript: htmlMark('sub'),
  superscript: htmlMark('sup'),
  underline: htmlMark('u'),
} as unknown as MdRules
