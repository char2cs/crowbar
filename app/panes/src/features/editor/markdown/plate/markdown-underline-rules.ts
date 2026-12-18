import type { MdRules } from '@platejs/markdown'

type UnderlineRule = NonNullable<MdRules['underline']>
type Serialized = ReturnType<NonNullable<UnderlineRule['serialize']>>

export const underlineMarkdownRules: MdRules = {
  underline: {
    mark: true,
    serialize(node) {
      return {
        type: 'html',
        value: `<u>${(node as { text?: string }).text ?? ''}</u>`,
      } as unknown as Serialized
    },
  },
}
