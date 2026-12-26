import { create } from 'zustand'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'

export interface DraftPick {
  provider: string
  model: string
  effort: string
  permissionLevel: PermissionLevel | ''
}

export const NO_PICK: DraftPick = { provider: '', model: '', effort: '', permissionLevel: '' }

export const useDraftPickStore = create<Record<string, DraftPick | undefined>>()(() => ({}))

export function pickForDraft(draftId: string, change: Partial<DraftPick>): void {
  useDraftPickStore.setState((s) => ({ [draftId]: { ...(s[draftId] ?? NO_PICK), ...change } }))
}

export function forgetDraftPick(draftId: string): void {
  useDraftPickStore.setState({ [draftId]: undefined })
}

export function moveDraftPick(from: string, to: string): void {
  const moved = useDraftPickStore.getState()[from]
  if (!moved) return
  useDraftPickStore.setState({ [to]: moved, [from]: undefined })
}
