'use client'

import type { PlateEditor } from 'platejs/react'

import { insertCallout } from '@platejs/callout'
import { insertCodeBlock, toggleCodeBlock } from '@platejs/code-block'
import { triggerFloatingLink } from '@platejs/link/react'
import { insertEquation, insertInlineEquation } from '@platejs/math'
import { TablePlugin } from '@platejs/table/react'
import { type NodeEntry, type Path, type TElement, KEYS, PathApi } from 'platejs'

const insertList = (editor: PlateEditor, type: string) => {
  editor.tf.insertNodes(editor.api.create.block({ indent: 1, listStyleType: type }), {
    select: true,
  })
}

const createBlockquote = (editor: PlateEditor) => ({
  children: [editor.api.create.block({ type: KEYS.p })],
  type: KEYS.blockquote,
})

const selectBlockquoteStart = (editor: PlateEditor, path: Path) => {
  const start = editor.api.start(path.concat([0]))

  if (start) {
    editor.tf.select(start)
  }
}

const insertBlockMap: Record<string, (editor: PlateEditor, type: string) => void> = {
  [KEYS.listTodo]: insertList,
  [KEYS.ol]: insertList,
  [KEYS.ul]: insertList,
  [KEYS.callout]: (editor) => insertCallout(editor, { select: true }),
  [KEYS.codeBlock]: (editor) => insertCodeBlock(editor, { select: true }),
  [KEYS.equation]: (editor) => insertEquation(editor, { select: true }),
  [KEYS.table]: (editor) => editor.getTransforms(TablePlugin).insert.table({}, { select: true }),
}

const insertInlineMap: Record<string, (editor: PlateEditor, type: string) => void> = {
  [KEYS.inlineEquation]: (editor) => insertInlineEquation(editor, '', { select: true }),
  [KEYS.link]: (editor) => triggerFloatingLink(editor, { focused: true }),
}

type InsertBlockOptions = {
  upsert?: boolean
}

const insertBlockquote = (
  editor: PlateEditor,
  path: Path,
  current: { empty: boolean; same: boolean },
) => {
  const insertPath = PathApi.next(path)
  const replacesCurrent = current.empty && !current.same

  editor.tf.insertNodes(createBlockquote(editor), { at: insertPath })
  if (replacesCurrent) editor.tf.removeNodes({ at: path })
  selectBlockquoteStart(editor, replacesCurrent ? path : insertPath)
}

const insertPlainOrMapped = (editor: PlateEditor, type: string, path: Path) => {
  if (type in insertBlockMap) return insertBlockMap[type](editor, type)
  editor.tf.insertNodes(editor.api.create.block({ type }), {
    at: PathApi.next(path),
    select: true,
  })
}

const insertAfterBlock = (editor: PlateEditor, type: string, entry: NodeEntry<TElement>) => {
  const [currentNode, path] = entry
  const empty = editor.api.isEmpty(currentNode)
  const same = type === getBlockType(currentNode)

  if (type === KEYS.blockquote) return insertBlockquote(editor, path, { empty, same })
  insertPlainOrMapped(editor, type, path)
  if (!same) editor.tf.removeNodes({ previousEmptyBlock: true })
}

export const insertBlock = (
  editor: PlateEditor,
  type: string,
  options: InsertBlockOptions = {},
) => {
  const { upsert = false } = options

  editor.tf.withoutNormalizing(() => {
    const block = editor.api.block()
    if (!block) return

    const alreadyEmptyOfType =
      upsert && editor.api.isEmpty(block[0]) && type === getBlockType(block[0])
    if (alreadyEmptyOfType) return

    insertAfterBlock(editor, type, block)
  })
}

export const insertInlineElement = (editor: PlateEditor, type: string) => {
  if (insertInlineMap[type]) {
    insertInlineMap[type](editor, type)
  }
}

const setList = (editor: PlateEditor, type: string, entry: NodeEntry<TElement>) => {
  editor.tf.setNodes(editor.api.create.block({ indent: 1, listStyleType: type }), {
    at: entry[1],
  })
}

const setBlockMap: Record<
  string,
  (editor: PlateEditor, type: string, entry: NodeEntry<TElement>) => void
> = {
  [KEYS.listTodo]: setList,
  [KEYS.ol]: setList,
  [KEYS.ul]: setList,
  [KEYS.codeBlock]: (editor) => toggleCodeBlock(editor),
}

const setBlockquote = (editor: PlateEditor, at: Path | undefined) => {
  const target = at ?? editor.selection
  const alreadyQuoted = !target || editor.api.some({ at: target, match: { type: KEYS.blockquote } })
  if (alreadyQuoted) return

  editor.tf.toggleBlock(KEYS.blockquote, { ...(at ? { at } : {}), wrap: true })
}

const setEntryType = (editor: PlateEditor, type: string, entry: NodeEntry<TElement>) => {
  const [node, path] = entry

  if (node[KEYS.listType]) editor.tf.unsetNodes([KEYS.listType, 'indent'], { at: path })
  if (type in setBlockMap) return setBlockMap[type](editor, type, entry)
  if (node.type !== type) editor.tf.setNodes({ type }, { at: path })
}

const setEntries = (editor: PlateEditor, type: string, at: Path | undefined) => {
  const entry = at ? editor.api.node<TElement>(at) : undefined
  const entries = entry ? [entry] : editor.api.blocks({ mode: 'lowest' })
  entries.forEach((e) => setEntryType(editor, type, e))
}

export const setBlockType = (editor: PlateEditor, type: string, { at }: { at?: Path } = {}) => {
  editor.tf.withoutNormalizing(() => {
    if (type === KEYS.blockquote) return setBlockquote(editor, at)
    setEntries(editor, type, at)
  })
}

const LIST_TYPES = [KEYS.ol, KEYS.listTodo] as const

const getBlockType = (block: TElement) => {
  const listType = block[KEYS.listType]
  if (!listType) return block.type
  return LIST_TYPES.find((type) => type === listType) ?? KEYS.ul
}
