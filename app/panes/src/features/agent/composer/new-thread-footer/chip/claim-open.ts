import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { claimAutoOpen } from '@/features/agent/composer/new-thread-footer/feed/footer-values'

export type ClaimOpen = () => false | { typed: boolean }

export function claimOpenOf(draftId: string): ClaimOpen {
  return () => claimAutoOpen(draftId) && { typed: readDraft(draftId).trim() !== '' }
}
