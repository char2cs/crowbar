import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

interface DraftAttempt {
  threadId: string
  place: string
}

const attemptKey = (draftId: string) => `crowbar:draft-attempt:v2:${encodeURIComponent(draftId)}`

function attemptOf(draftId: string): DraftAttempt | null {
  const stored = readLocal(attemptKey(draftId))
  return stored ? (JSON.parse(stored) as DraftAttempt) : null
}

export function attemptDraft(draftId: string, place: string): string {
  const before = attemptOf(draftId)
  if (before?.place === place) return before.threadId
  const threadId = crypto.randomUUID()
  writeLocal(attemptKey(draftId), JSON.stringify({ threadId, place }))
  return threadId
}

export function forgetDraftAttempt(draftId: string): void {
  removeLocal(attemptKey(draftId))
}
