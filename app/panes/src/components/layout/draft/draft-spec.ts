import type { DraftTarget } from '@/entries/document/draft-target'

export interface DraftSpec extends DraftTarget {
  paneId: string
  draftId: string
}
