import type { DocumentTarget } from '@/lib/api/document/documents'
import type { OpenDocumentOptions } from '@/features/editor/documents/open/open-document-options'

export interface RevealTarget extends Pick<OpenDocumentOptions, 'paneId' | 'onRefused'> {
  doc: DocumentTarget
  position?: { line: number; character: number }
  beforeShow?: (bufferId: string) => void
}
