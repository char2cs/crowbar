import { readLocal, removeLocal, writeLocal } from '@/lib/local-storage'

interface DraftBox {
  read: () => string
  write: (markdown: string) => void
}

const openBoxes = new Map<string, DraftBox>()

const draftKey = (chatId: string) => `crowbar:agent-draft:v1:${encodeURIComponent(chatId)}`

export function loadDraft(chatId: string): string {
  return readLocal(draftKey(chatId)) ?? ''
}

export function saveDraft(chatId: string, markdown: string): void {
  if (markdown.trim()) writeLocal(draftKey(chatId), markdown)
  else forgetDraft(chatId)
}

export function openDraftBox(chatId: string, box: DraftBox): () => void {
  openBoxes.set(chatId, box)
  return () => {
    if (openBoxes.get(chatId) === box) openBoxes.delete(chatId)
  }
}

export function readDraft(chatId: string): string {
  return openBoxes.get(chatId)?.read() ?? loadDraft(chatId)
}

export function writeDraft(chatId: string, markdown: string): void {
  const box = openBoxes.get(chatId)
  if (box) return box.write(markdown)
  saveDraft(chatId, markdown)
}

export function forgetDraft(chatId: string): void {
  removeLocal(draftKey(chatId))
}
