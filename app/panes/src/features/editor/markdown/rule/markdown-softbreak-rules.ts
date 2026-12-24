import { defaultRules, type MdRules } from '@platejs/markdown'
import { required } from './markdown-required'

type Leaf = { text?: string; softBreak?: boolean }
type MdNode = { value?: unknown; children?: MdNode[] }

const SOFT = '\uE000'

function restoreSoftBreaks(node: MdNode): void {
  if (typeof node.value === 'string') node.value = node.value.replaceAll(SOFT, '\n')
  node.children?.forEach(restoreSoftBreaks)
}

const paragraph = required(defaultRules.p, 'p rule')
const serializeParagraph = required(paragraph.serialize, 'p serializer')

type TextRule = NonNullable<MdRules['text']>
type Deserialized = ReturnType<NonNullable<TextRule['deserialize']>>

export const softBreakMarkdownRules: MdRules = {
  text: {
    deserialize(mdastNode, deco) {
      const value = (mdastNode as { value?: string }).value ?? ''
      const parts = value.split(/(\r?\n)/).filter((part) => part !== '')
      if (parts.length === 0) return { ...deco, text: '' }
      return parts.map((part) =>
        part.endsWith('\n') ? { ...deco, text: part, softBreak: true } : { ...deco, text: part },
      ) as unknown as Deserialized
    },
  },
  p: {
    deserialize: paragraph.deserialize,
    serialize(node, options) {
      const all = node.children as Leaf[]
      const written = all.filter((child) => child.text !== '')
      const children = (written.length > 0 ? written : all).map((child) =>
        child.softBreak && child.text
          ? { ...child, text: child.text.replace(/\r?\n/g, SOFT) }
          : child,
      )
      const md = serializeParagraph({ ...node, children } as typeof node, options)
      restoreSoftBreaks(md as MdNode)
      return md
    },
  },
}
