import type { DocumentRef } from '@/lib/api/document/documents'

export type OpenDocumentModel = (ref: DocumentRef, text: string, savedText?: string) => void
