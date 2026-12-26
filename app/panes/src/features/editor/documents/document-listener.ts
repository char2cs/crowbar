import type { DocumentRef } from '@/lib/api/document/documents'

export interface DocumentListener {
  becameDirty(uri: string): void
  becameClean(uri: string): void
  contentChanged(uri: string): void
  opened(uri: string, ref: DocumentRef): void
  released(uri: string): void
}
