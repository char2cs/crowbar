import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'
import type { AnswerKey } from '@/features/agent/composer/draft/persist/answer-key'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

interface AnswerDraft {
  byQuestion?: Record<string, string[]>
  step?: number
  values?: FormValues | null
}

const draftKey = (chatId: string) => `crowbar:agent-answer:v1:${encodeURIComponent(chatId)}`

function readAll(chatId: string): Record<string, AnswerDraft> {
  const stored = readLocal(draftKey(chatId))
  return stored ? (JSON.parse(stored) as Record<string, AnswerDraft>) : {}
}

function writeAll(chatId: string, drafts: Record<string, AnswerDraft>): void {
  if (Object.keys(drafts).length === 0) return removeLocal(draftKey(chatId))
  writeLocal(draftKey(chatId), JSON.stringify(drafts))
}

export function readAnswerDraft({ chatId, choiceId }: AnswerKey): AnswerDraft {
  return readAll(chatId)[choiceId] ?? {}
}

function answered(patch: AnswerDraft): AnswerDraft {
  const { byQuestion, step, values } = patch
  const given = Object.entries({ byQuestion, step, values }).filter(([, v]) => v !== undefined)
  return Object.fromEntries(given) as AnswerDraft
}

export function keepAnswerDraft({ chatId, choiceId }: AnswerKey, patch: AnswerDraft): void {
  const changed = answered(patch)
  if (Object.keys(changed).length === 0) return
  const drafts = readAll(chatId)
  writeAll(chatId, { ...drafts, [choiceId]: { ...drafts[choiceId], ...changed } })
}

export function dropAnswerDraft({ chatId, choiceId }: AnswerKey): void {
  const drafts = readAll(chatId)
  delete drafts[choiceId]
  writeAll(chatId, drafts)
}
