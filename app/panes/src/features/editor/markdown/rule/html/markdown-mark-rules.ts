import {
  convertChildrenDeserialize,
  type MdRules,
  type SerializeMdOptions,
} from '@platejs/markdown'

type Options = NonNullable<SerializeMdOptions['remarkStringifyOptions']>
type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]

const HTML_MARKS = {
  highlight: 'mark',
  kbd: 'kbd',
  subscript: 'sub',
  superscript: 'sup',
  underline: 'u',
}

const HTML = 'html'
const nodeType = (tag: string) => `${tag}TextMark`
const FLOW_PARENT = /^(root|blockquote|listItem|footnoteDefinition)$/
const CLOSING_TAG = new RegExp(`^</(${Object.values(HTML_MARKS).join('|')})>$`)

const MARKABLE = /^(text|inlineCode|emphasis|strong|delete|\w+TextMark)$/

const isMarkable = (node: Mdast): boolean =>
  MARKABLE.test(node.type) && (node.children ?? []).every(isMarkable)

const holds = (node: Mdast, type: string): boolean =>
  node.type === type || (node.children ?? []).some((child) => holds(child, type))

function closeMark(before: Mdast[], node: Mdast): Mdast[] {
  const tag = node.type === HTML ? CLOSING_TAG.exec(node.value ?? '')?.[1] : undefined
  const openers = before.map((sibling) => (sibling.type === HTML ? sibling.value : ''))
  const at = openers.lastIndexOf(`<${tag}>`)
  const inner = before.slice(at + 1)
  const opened = Boolean(tag) && at >= 0
  const wraps = inner.length > 0 && inner.every(isMarkable)
  const nests = inner.some((child) => holds(child, nodeType(tag ?? '')))
  const folds = opened && wraps && !nests
  if (!tag || !folds) return [...before, node]
  return [...before.slice(0, at), { type: nodeType(tag), children: inner }]
}

const asInline = (node: Mdast): Mdast =>
  node.type === HTML ? { ...node, data: { inline: true } } : node

function foldHtmlMarks(node: Mdast): Mdast {
  if (!node.children) return node
  const children = node.children.map(foldHtmlMarks)
  if (FLOW_PARENT.test(node.type)) return { ...node, children }
  return { ...node, children: children.reduce(closeMark, []).map(asInline) }
}

interface Mdast {
  type: string
  value?: string
  children?: Mdast[]
  data?: { inline: boolean }
}

type Handler = NonNullable<NonNullable<Options['handlers']>['strong']>

function htmlHandler(tag: string): Handler {
  const handler: Handler = (node, _, state, info) => {
    const inner = state.containerPhrasing(node, { ...info, before: '>', after: '<' })
    return `<${tag}>${inner}</${tag}>`
  }
  return Object.assign(handler, { peek: () => '<' })
}

const EMPHASIS = /^(strong|emphasis|delete)$/

function tagsOutside(node: Mdast): Mdast {
  if (!node.children) return node
  const settled = { ...node, children: node.children.map(tagsOutside) }
  const [only, ...others] = settled.children
  const wrapsOneTag = others.length === 0 && /TextMark$/.test(only?.type ?? '')
  const swaps = EMPHASIS.test(node.type) && wrapsOneTag
  if (!only || !swaps) return settled
  return { ...only, children: [{ ...settled, children: only.children }] }
}

const rootHandler: NonNullable<Options['handlers']>['root'] = (node, _, state, info) => {
  const tree = tagsOutside(node as Mdast) as typeof node
  const inline = tree.children.some((child: Mdast) => child.type === 'text')
  if (inline) return state.containerPhrasing(tree as never, info)
  return state.containerFlow(tree, info)
}

const inlineHtml: Handler = Object.assign(((node) => (node as Mdast).value ?? '') as Handler, {
  peek: () => '<',
})

const MDX_COMMENT = /\{\/\\\*[\s\S]*?\\\*\/\}/g

const textHandler: Handler = (node, _, state, info) =>
  state
    .safe((node as Mdast).value, info)
    .replace(MDX_COMMENT, (comment) => comment.replace(/\\(?=\*)/g, ''))

const handlers = {
  root: rootHandler,
  text: textHandler,
  inlineHtml,
  ...Object.fromEntries(Object.values(HTML_MARKS).map((tag) => [nodeType(tag), htmlHandler(tag)])),
}

export function remarkHtmlMarks(this: ThisParameterType<RemarkPlugin>) {
  const data = this.data() as { toMarkdownExtensions?: Options[] }
  data.toMarkdownExtensions = [...(data.toMarkdownExtensions ?? []), { handlers }]
  const reader = this as unknown as { parser?: (...args: unknown[]) => Mdast }
  const parse = reader.parser
  if (parse) reader.parser = (...args) => foldHtmlMarks(parse(...args))
}

type Children = Parameters<typeof convertChildrenDeserialize>

function htmlMarkRules(key: string, tag: string) {
  const writer = { mark: true, serialize: () => ({ type: nodeType(tag) }) }
  const reader = {
    deserialize: (node: { children: Children[0] }, deco: Children[1], options: Children[2]) =>
      convertChildrenDeserialize(node.children, { [key]: true, ...deco }, options),
  }
  return [
    [key, writer],
    [nodeType(tag), reader],
  ]
}

export const markMarkdownRules = Object.fromEntries(
  Object.entries(HTML_MARKS).flatMap(([key, tag]) => htmlMarkRules(key, tag)),
) as unknown as MdRules
