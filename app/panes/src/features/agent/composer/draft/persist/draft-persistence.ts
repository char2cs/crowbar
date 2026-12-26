import type { Value } from 'platejs'
import { createPlateEditor } from 'platejs/react'
import { settlePendingImageInto } from '@/features/agent/composer/plate/chat-attachment-insert'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import {
  chatMarkdownToValue,
  chatValueToMarkdown,
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { blankParagraph } from '@/features/agent/composer/plate/shape/chat-composer-structure'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

interface DraftBox {
  read: () => string
  write: (markdown: string) => void
  settlePicture: (objectUrl: string, markdown: string | null) => void
}

interface StoredNode {
  type?: string
  url?: string
  children?: StoredNode[]
}

const OBJECT_URL = 'blob:'

function createDraftBoxes() {
  const boxes = new Map<string, DraftBox>()
  const uploading = new Set<string>()
  const of = (chatId: string) => boxes.get(chatId)
  function close(chatId: string, box: DraftBox): void {
    if (boxes.get(chatId) === box) boxes.delete(chatId)
  }
  function open(chatId: string, box: DraftBox): () => void {
    boxes.set(chatId, box)
    return () => close(chatId, box)
  }
  return { of, open, uploading }
}

const boxes = createDraftBoxes()

const draftKey = (chatId: string) => `crowbar:agent-draft:v2:${encodeURIComponent(chatId)}`

function outlived(node: StoredNode): boolean {
  if (node.type !== 'img' || !node.url?.startsWith(OBJECT_URL)) return false
  return !boxes.uploading.has(node.url)
}

function living(nodes: StoredNode[]): StoredNode[] {
  return nodes.flatMap((node) => {
    if (outlived(node)) return []
    if (!node.children) return [node]
    const children = living(node.children)
    return [{ ...node, children: children.length > 0 ? children : [{ text: '' } as StoredNode] }]
  })
}

export function storedDraft(chatId: string): Value | null {
  const stored = readLocal(draftKey(chatId))
  return stored ? (living(JSON.parse(stored) as StoredNode[]) as Value) : null
}

export function keepDraft(chatId: string, value: Value): void {
  if (value.every(blankParagraph)) return removeLocal(draftKey(chatId))
  writeLocal(draftKey(chatId), JSON.stringify(value))
}

function storedMarkdown(chatId: string): string {
  const value = storedDraft(chatId)
  return value ? chatValueToMarkdown(value) : ''
}

export const openDraftBox = boxes.open

export function holdDraftPicture(objectUrl: string): void {
  boxes.uploading.add(objectUrl)
}

function settleStoredPicture(chatId: string, objectUrl: string, markdown: string | null): void {
  const value = storedDraft(chatId)
  if (!value) return
  const editor = createPlateEditor({ plugins: chatComposerPlugins, value })
  settlePendingImageInto(editor, objectUrl, markdown)
  keepDraft(chatId, editor.children as Value)
}

function settleWhereHeld(chatId: string, objectUrl: string, markdown: string | null): void {
  const box = boxes.of(chatId)
  if (box) return box.settlePicture(objectUrl, markdown)
  settleStoredPicture(chatId, objectUrl, markdown)
}

export function settleDraftPicture(
  chatId: string,
  objectUrl: string,
  markdown: string | null,
): void {
  settleWhereHeld(chatId, objectUrl, markdown)
  boxes.uploading.delete(objectUrl)
}

export function readDraft(chatId: string): string {
  return boxes.of(chatId)?.read() ?? storedMarkdown(chatId)
}

export function writeDraft(chatId: string, markdown: string): void {
  const box = boxes.of(chatId)
  if (box) return box.write(markdown)
  keepDraft(chatId, chatMarkdownToValue(markdown))
}
