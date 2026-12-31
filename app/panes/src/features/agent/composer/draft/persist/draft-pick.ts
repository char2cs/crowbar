import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import { createLocalRecord } from '@/lib/persistence/local-record'

export interface DraftPick {
  provider: string
  model: string
  effort: string
  permissionLevel: PermissionLevel | ''
}

const NO_PICK: DraftPick = { provider: '', model: '', effort: '', permissionLevel: '' }

const picks = createLocalRecord<DraftPick>('crowbar:draft-pick:v1')

export function useDraftPick(draftId: string): DraftPick {
  return picks.useValue(draftId) ?? NO_PICK
}

export function pickForDraft(draftId: string, change: Partial<DraftPick>): void {
  picks.write(draftId, { ...(picks.read(draftId) ?? NO_PICK), ...change })
}

export const forgetDraftPick = picks.forget
