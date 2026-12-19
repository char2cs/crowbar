import { create } from 'zustand'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'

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
