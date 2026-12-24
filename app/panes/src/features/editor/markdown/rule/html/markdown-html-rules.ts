import { MarkdownPlugin, type MdRules } from '@platejs/markdown'
import type { SlateEditor } from 'platejs'

const HTML = 'html'
const ENDS_A_PARAGRAPH =
  /^<(!|\?|\/?(address|article|aside|blockquote|body|details|dialog|dd|div|dl|dt|fieldset|figure|footer|form|h\d|head|header|hr|html|li|main|menu|nav|ol|p|pre|script|section|style|summary|table|tbody|td|textarea|tfoot|th|thead|tr|ul)[\s/>])/i

type Html = { html?: string; inline?: boolean; preview?: string; ownLine?: boolean }

type HtmlRule = NonNullable<MdRules[typeof HTML]>
type Deserialized = ReturnType<NonNullable<HtmlRule['deserialize']>>
type Serialized = ReturnType<NonNullable<HtmlRule['serialize']>>

export const htmlMarkdownRules: MdRules = {
  html: {
    deserialize(mdastNode) {
      const { value, data } = mdastNode as { value?: string; data?: Html }
      return {
        type: HTML,
        html: value ?? '',
        ...(data?.inline && { inline: true }),
        ...(data?.preview && { preview: data.preview }),
        ...(data?.ownLine && { ownLine: true }),
        children: [{ text: '' }],
      } as unknown as Deserialized
    },
    serialize(node) {
      const { html = '', inline, ownLine } = node as Html
      const inText = inline && (ownLine || !ENDS_A_PARAGRAPH.test(html))
      return {
        type: inText ? 'inlineHtml' : HTML,
        value: html,
      } as unknown as Serialized
    },
  },
}

export const pasteAsWritten = ({ editor }: { editor: SlateEditor }) => ({
  parser: {
    deserialize: ({ data }: { data: string }) =>
      editor.getApi(MarkdownPlugin).markdown.deserialize(data, { withoutMdx: true }),
  },
})
