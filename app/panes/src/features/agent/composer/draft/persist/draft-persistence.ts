import type { Value } from 'platejs'
import {
  chatMarkdownToValue,
  chatValueToMarkdown,
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { blankParagraph } from '@/features/agent/composer/plate/shape/chat-composer-structure'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

interface DraftBox {
  read: () => string
  write: (markdown: string) => void
}

function createDraftBoxes() {
  const boxes = new Map<string, DraftBox>()
  const of = (chatId: string) => boxes.get(chatId)
  function close(chatId: string, box: DraftBox): void {
    if (boxes.get(chatId) === box) boxes.delete(chatId)
  }
  function open(chatId: string, box: DraftBox): () => void {
    boxes.set(chatId, box)
    return () => close(chatId, box)
  }
  return { of, open }
}

const boxes = createDraftBoxes()

const draftKey = (chatId: string) => `crowbar:agent-draft:v2:${encodeURIComponent(chatId)}`

export function storedDraft(chatId: string): Value | null {
  const stored = readLocal(draftKey(chatId))
  return stored ? (JSON.parse(stored) as Value) : null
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

export function readDraft(chatId: string): string {
  return boxes.of(chatId)?.read() ?? storedMarkdown(chatId)
}

export function writeDraft(chatId: string, markdown: string): void {
  const box = boxes.of(chatId)
  if (box) return box.write(markdown)
  keepDraft(chatId, chatMarkdownToValue(markdown))
}
