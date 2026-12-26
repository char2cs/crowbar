import type { DocumentRef } from '@/lib/api/document/document-ref'

export type DocumentTarget = DocumentRef | { absolutePath: string }
