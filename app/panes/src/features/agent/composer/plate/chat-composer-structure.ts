import {
  KEYS,
  NodeApi,
  RangeApi,
  type Descendant,
  type TCodeBlockElement,
  type TElement,
} from 'platejs'
import type { PlateEditor } from 'platejs/react'
import { createPlatePlugin } from 'platejs/react'
import { parseAttachmentLang } from '@/features/agent/composer/plate/attachments/attachment-lang'

const LINE = 'p'
const FENCE = 'code_block'
const IMAGE = 'img'

export function blankParagraph(node: Descendant): boolean {
  const markup = Object.keys(node).filter((key) => key !== 'id' && key !== 'children')
  const isLine = 'type' in node && node.type === LINE
  if (!isLine || markup.length > 1) return false
  return NodeApi.string(node).trim() === ''
}

const emptyLine = (): TElement => ({ type: LINE, children: [{ text: '' }] })

function topLevelBlockStart(editor: PlateEditor): number | null {
  const { selection } = editor
  if (!selection || !RangeApi.isCollapsed(selection)) return null
  const entry = editor.api.above({ match: (n) => editor.api.isBlock(n), mode: 'lowest' })
  if (!entry || entry[1].length !== 1) return null
  return editor.api.isStart(selection.anchor, entry[1]) ? entry[1][0] : null
}

const fenceLang = (node: TElement | undefined): string | undefined =>
  node?.type === FENCE ? ((node as TCodeBlockElement).lang ?? undefined) : undefined

function isAttachmentBlock(editor: PlateEditor, node: TElement | undefined): boolean {
  if (!node) return false
  return editor.api.isVoid(node) || !!parseAttachmentLang(fenceLang(node))
}

function attachmentStart(editor: PlateEditor, index: number): number {
  const isPngSibling =
    editor.children[index]?.type === IMAGE &&
    parseAttachmentLang(fenceLang(editor.children[index - 1]))?.kind === 'excalidraw'
  return isPngSibling ? index - 1 : index
}

type Transforms = PlateEditor['tf']
type Tab = Transforms['tab']
type DeleteBackward = Transforms['deleteBackward']
type InsertBreak = Transforms['insertBreak']
type NormalizeNode = Transforms['normalizeNode']

function selectStart(editor: PlateEditor) {
  const start = editor.api.start([])
  if (start) editor.tf.select(start)
}

function overrideTab(editor: PlateEditor, tab: Tab): Tab {
  return (options) => {
    const block = editor.api.block()?.[0] as (TElement & { listStyleType?: string }) | undefined
    const inCode = editor.api.some({ match: { type: editor.getType(KEYS.codeBlock) } })
    if (!block?.listStyleType && !inCode) return false
    return tab(options)
  }
}

function attachmentBefore(editor: PlateEditor): number | null {
  const index = topLevelBlockStart(editor)
  if (index === null || index === 0) return null
  return isAttachmentBlock(editor, editor.children[index - 1]) ? index : null
}

function removeAttachmentBefore(editor: PlateEditor, index: number) {
  const first = attachmentStart(editor, index - 1)
  editor.tf.withoutNormalizing(() => {
    for (let at = index - 1; at >= first; at--) editor.tf.removeNodes({ at: [at] })
  })
}

function overrideDeleteBackward(
  editor: PlateEditor,
  deleteBackward: DeleteBackward,
): DeleteBackward {
  return (unit) => {
    const index = attachmentBefore(editor)
    if (index === null) return deleteBackward(unit)
    removeAttachmentBefore(editor, index)
  }
}

function isBlankComposer(editor: PlateEditor): boolean {
  const { children } = editor
  if (children.length === 0 || !children.every(blankParagraph)) return false
  return children.length > 1 || children.some((node) => NodeApi.string(node) !== '')
}

function resetToEmptyLine(editor: PlateEditor) {
  editor.tf.withoutNormalizing(() => {
    for (let at = editor.children.length - 1; at >= 0; at--) editor.tf.removeNodes({ at: [at] })
    editor.tf.insertNodes(emptyLine(), { at: [0] })
    selectStart(editor)
  })
}

function ensureTrailingLine(editor: PlateEditor): boolean {
  const last = editor.children.at(-1)
  if (last?.type === LINE) return false
  editor.tf.insertNodes(emptyLine(), { at: [editor.children.length] })
  if (!last && !editor.selection) selectStart(editor)
  return true
}

function normalizeRoot(editor: PlateEditor): boolean {
  if (!isBlankComposer(editor)) return ensureTrailingLine(editor)
  resetToEmptyLine(editor)
  return true
}

function overrideNormalizeNode(editor: PlateEditor, normalizeNode: NormalizeNode): NormalizeNode {
  return (entry) => {
    if (entry[1].length === 0 && normalizeRoot(editor)) return
    normalizeNode(entry)
  }
}

export const chatComposerStructurePlugin = createPlatePlugin({
  key: 'agent-chat-structure',
  transformInitialValue: ({ value }) =>
    value.at(-1)?.type === LINE ? value : [...value, emptyLine()],
}).overrideEditor(({ editor, tf: { deleteBackward, normalizeNode, tab } }) => ({
  transforms: {
    tab: overrideTab(editor, tab),
    deleteBackward: overrideDeleteBackward(editor, deleteBackward),
    normalizeNode: overrideNormalizeNode(editor, normalizeNode),
  },
}))

const TITLE = 'h1'

function inTitleBlock(editor: PlateEditor, isDocument: () => boolean): boolean {
  const first = editor.children[0]
  return isDocument() && editor.selection?.anchor.path[0] === 0 && first?.type === TITLE
}

function breakAtTitleEnd(editor: PlateEditor): boolean {
  const { selection } = editor
  if (!selection || editor.children[1]?.type !== LINE) return false
  if (!editor.api.isEnd(selection.anchor, [0])) return false
  const body = editor.api.start([1])
  if (body) editor.tf.select(body)
  return true
}

function overrideInsertBreak(
  editor: PlateEditor,
  isDocument: () => boolean,
  insertBreak: InsertBreak,
): InsertBreak {
  return () => {
    const inTitle = inTitleBlock(editor, isDocument)
    if (inTitle && breakAtTitleEnd(editor)) return
    insertBreak()
    if (inTitle && editor.children[1]?.type === TITLE)
      editor.tf.setNodes({ type: LINE }, { at: [1] })
  }
}

function retypedFirstLine(first: Descendant): string | null {
  const text = NodeApi.string(first)
  const becomesTitle = first.type === LINE && text.trim() !== '' && !text.startsWith('/')
  if (becomesTitle) return TITLE
  return first.type === TITLE && text === '' ? LINE : null
}

function retypeFirstLine(editor: PlateEditor, isDocument: () => boolean): boolean {
  const first = editor.children[0]
  if (!first || !isDocument()) return false
  const retype = retypedFirstLine(first)
  if (!retype) return false
  editor.tf.setNodes({ type: retype }, { at: [0] })
  return true
}

function overrideTitleNormalizeNode(
  editor: PlateEditor,
  isDocument: () => boolean,
  normalizeNode: NormalizeNode,
): NormalizeNode {
  return (entry) => {
    if (entry[1].length === 0 && retypeFirstLine(editor, isDocument)) return
    normalizeNode(entry)
  }
}

function titleTransforms(
  editor: PlateEditor,
  isDocument: () => boolean,
  tf: Pick<Transforms, 'insertBreak' | 'normalizeNode'>,
) {
  return {
    insertBreak: overrideInsertBreak(editor, isDocument, tf.insertBreak),
    normalizeNode: overrideTitleNormalizeNode(editor, isDocument, tf.normalizeNode),
  }
}

export function createDocumentTitlePlugin(isDocument: () => boolean) {
  return createPlatePlugin({ key: 'agent-chat-title' }).overrideEditor(({ editor, tf }) => ({
    transforms: titleTransforms(editor, isDocument, tf),
  }))
}
