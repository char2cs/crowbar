import type { DocumentRef } from '@/lib/api/document/document-ref'

export interface DocumentRead {
  ref: DocumentRef
  text: string
}
