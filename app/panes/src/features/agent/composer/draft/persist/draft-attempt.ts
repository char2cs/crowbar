import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

interface DraftAttempt {
  threadId: string
  content: string
}

const attemptKey = (draftId: string) => `crowbar:draft-attempt:v1:${encodeURIComponent(draftId)}`

function attemptOf(draftId: string): DraftAttempt | null {
  const stored = readLocal(attemptKey(draftId))
  return stored ? (JSON.parse(stored) as DraftAttempt) : null
}

export function attemptDraft(draftId: string, content: string): string {
  const before = attemptOf(draftId)
  if (before?.content === content) return before.threadId
  const threadId = crypto.randomUUID()
  writeLocal(attemptKey(draftId), JSON.stringify({ threadId, content }))
  return threadId
}

export function forgetDraftAttempt(draftId: string): void {
  removeLocal(attemptKey(draftId))
}
