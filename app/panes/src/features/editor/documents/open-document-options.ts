import type { DocumentUnavailable } from '@/features/panes/types/document-unavailable'

export interface OpenDocumentOptions {
  preview?: boolean
  paneId?: string
  beforeShow?: (bufferId: string) => void
  onRefused?: (reason: DocumentUnavailable) => void
}
