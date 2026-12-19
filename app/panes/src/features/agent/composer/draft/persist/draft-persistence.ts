import type { Value } from 'platejs'
import {
  chatMarkdownToValue,
  chatValueToMarkdown,
<<<<<<< HEAD:app/panes/src/features/agent/composer/lib/draft-persistence.ts
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { blankParagraph } from '@/features/agent/composer/plate/shape/chat-composer-structure'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'
=======
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { blankParagraph } from '@/features/agent/composer/plate/shape/chat-composer-structure'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/draft/persist/draft-persistence.ts

interface DraftBox {
  read: () => string
  write: (markdown: string) => void
}

const openBoxes = new Map<string, DraftBox>()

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

export function openDraftBox(chatId: string, box: DraftBox): () => void {
  openBoxes.set(chatId, box)
  return () => {
    if (openBoxes.get(chatId) === box) openBoxes.delete(chatId)
  }
}

export function readDraft(chatId: string): string {
  return openBoxes.get(chatId)?.read() ?? storedMarkdown(chatId)
}

export function writeDraft(chatId: string, markdown: string): void {
  const box = openBoxes.get(chatId)
  if (box) return box.write(markdown)
  keepDraft(chatId, chatMarkdownToValue(markdown))
}
