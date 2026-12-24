import type { MdRules, SerializeMdOptions } from '@platejs/markdown'

type Options = NonNullable<SerializeMdOptions['remarkStringifyOptions']>
type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]

const HTML_MARKS = {
  highlight: 'mark',
  kbd: 'kbd',
  subscript: 'sub',
  superscript: 'sup',
  underline: 'u',
}

const nodeType = (tag: string) => `${tag}TextMark`

type Handler = NonNullable<NonNullable<Options['handlers']>['strong']>

function htmlHandler(tag: string): Handler {
  const handler: Handler = (node, _, state, info) => {
    const inner = state.containerPhrasing(node, { ...info, before: '>', after: '<' })
    return `<${tag}>${inner}</${tag}>`
  }
  return Object.assign(handler, { peek: () => '<' })
}

const handlers = Object.fromEntries(
  Object.values(HTML_MARKS).map((tag) => [nodeType(tag), htmlHandler(tag)]),
)

export function remarkHtmlMarks(this: ThisParameterType<RemarkPlugin>) {
  const data = this.data() as { toMarkdownExtensions?: Options[] }
  data.toMarkdownExtensions = [...(data.toMarkdownExtensions ?? []), { handlers }]
}

export const markMarkdownRules = Object.fromEntries(
  Object.entries(HTML_MARKS).map(([key, tag]) => [
    key,
    { mark: true, serialize: () => ({ type: nodeType(tag) }) },
  ]),
) as unknown as MdRules
