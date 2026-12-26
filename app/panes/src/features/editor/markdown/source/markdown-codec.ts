import {
  convertNodesDeserialize,
  getMergedOptionsDeserialize,
  MarkdownPlugin,
  markdownToAstProcessor,
} from '@platejs/markdown'
import { TextApi, type Descendant, type Value } from 'platejs'
import { createPlateEditor } from 'platejs/react'
import { createNodeKeys, serializeOverSource, type MarkdownSource } from './markdown-source'
import type { ParsedMarkdown } from '@/features/editor/markdown/source/parsed-markdown'

type PlateEditorPlugins = NonNullable<Parameters<typeof createPlateEditor>[0]>['plugins']
type HeadlessEditor = ReturnType<typeof createPlateEditor>
type AstChild = ReturnType<typeof markdownToAstProcessor>['children'][number]

const DESERIALIZE = { withoutMdx: true }

class MarkdownCodec {
  private deserializeEditor: HeadlessEditor | undefined
  private serializeEditor: HeadlessEditor | undefined
  private readonly keys = createNodeKeys()

  constructor(private readonly plugins: PlateEditorPlugins) {}

  toValue(md: string): Value {
    return this.deserializer().getApi(MarkdownPlugin).markdown.deserialize(md, DESERIALIZE)
  }

  parse(md: string): ParsedMarkdown {
    const editor = this.deserializer()
    const options = getMergedOptionsDeserialize(editor, DESERIALIZE)
    const root = markdownToAstProcessor(editor, md, DESERIALIZE)
    const source: MarkdownSource = { text: md, blocks: [] }
    const value = root.children.flatMap((child) => this.blockNodes(child, options, source))
    return { value, source }
  }

  toMarkdown(value: Value, source?: MarkdownSource): string {
    if (!source) return this.serialize(value)
    return serializeOverSource(value, source, (nodes) => this.serialize(nodes), this.keys)
  }

  private blockNodes(
    child: AstChild,
    options: ReturnType<typeof getMergedOptionsDeserialize>,
    source: MarkdownSource,
  ): Value {
    const nodes = convertNodesDeserialize([child], {}, options).map((node) =>
      TextApi.isText(node) ? { type: 'p', children: [node] } : node,
    ) as Value
    const { start, end } = child.position ?? {}
    if (start?.offset !== undefined && end?.offset !== undefined) {
      source.blocks.push({ start: start.offset, end: end.offset, keys: nodes.map(this.keys.keyOf) })
    }
    return nodes
  }

  private deserializer(): HeadlessEditor {
    this.deserializeEditor ??= createPlateEditor({ plugins: this.plugins })
    return this.deserializeEditor
  }

  private serialize(value: Descendant[]): string {
    this.serializeEditor ??= createPlateEditor({ plugins: this.plugins })
    this.serializeEditor.children = value as Value
    return this.serializeEditor.getApi(MarkdownPlugin).markdown.serialize()
  }
}

export function createMarkdownCodec(plugins: PlateEditorPlugins): MarkdownCodec {
  return new MarkdownCodec(plugins)
}
