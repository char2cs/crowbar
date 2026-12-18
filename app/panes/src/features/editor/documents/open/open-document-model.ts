import type { DocumentRef } from '@/lib/api/documents'

export type OpenDocumentModel = (ref: DocumentRef, text: string, savedText?: string) => void
