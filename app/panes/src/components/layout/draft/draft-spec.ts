import type { DraftTarget } from '@/entries/draft-target'

export interface DraftSpec extends DraftTarget {
  paneId: string
  draftId: string
}
