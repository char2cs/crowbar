import type { MdRules } from '@platejs/markdown'

const HTML = 'html'

type HtmlRule = NonNullable<MdRules[typeof HTML]>
type Deserialized = ReturnType<NonNullable<HtmlRule['deserialize']>>
type Serialized = ReturnType<NonNullable<HtmlRule['serialize']>>

export const htmlMarkdownRules: MdRules = {
  html: {
    deserialize(mdastNode) {
      return {
        type: HTML,
        html: (mdastNode as { value?: string }).value ?? '',
        children: [{ text: '' }],
      } as unknown as Deserialized
    },
    serialize(node) {
      return {
        type: HTML,
        value: (node as { html?: string }).html ?? '',
      } as unknown as Serialized
    },
  },
}
