import { create } from 'zustand'

const DRAFT_PREFIX = 'draft-'

export function newDraftChatId(): string {
  return `${DRAFT_PREFIX}${crypto.randomUUID()}`
}

export function placedDraftChatId(place: {
  spaceId: string
  folderId: string
  parentThreadId: string
  mode: string
}): string {
  const { spaceId, folderId, parentThreadId, mode } = place
  return `${DRAFT_PREFIX}${spaceId}.${folderId}.${parentThreadId}.${mode}`
}

export function isDraftChatId(id: string | null | undefined): boolean {
  return !!id && id.startsWith(DRAFT_PREFIX)
}

export const useDraftSendingStore = create<Record<string, boolean | undefined>>()(() => ({}))
