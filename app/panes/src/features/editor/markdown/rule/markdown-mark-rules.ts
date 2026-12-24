import type { MdRules } from '@platejs/markdown'

type MarkKey = 'highlight' | 'kbd' | 'subscript' | 'superscript' | 'underline'

function htmlMarkRule<K extends MarkKey>(tag: string): NonNullable<MdRules[K]> {
  return {
    mark: true,
    serialize(node: { text?: string }) {
      return { type: 'html', value: `<${tag}>${node.text ?? ''}</${tag}>` }
    },
  } as unknown as NonNullable<MdRules[K]>
}

export const markMarkdownRules: MdRules = {
  highlight: htmlMarkRule<'highlight'>('mark'),
  kbd: htmlMarkRule<'kbd'>('kbd'),
  subscript: htmlMarkRule<'subscript'>('sub'),
  superscript: htmlMarkRule<'superscript'>('sup'),
  underline: htmlMarkRule<'underline'>('u'),
}
