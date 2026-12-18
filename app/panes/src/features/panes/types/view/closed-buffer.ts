import type { DocumentRef } from '@/lib/api/document/documents'

export interface ClosedBuffer {
  authority: DocumentRef['authority']
  path: string
  name: string
  isPinned: boolean
  workspaceId: string
}
