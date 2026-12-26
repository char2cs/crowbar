import type { DocumentRef } from '@/lib/api/document/documents'
import type { DocumentUnavailable } from './document-unavailable'
import type { EditorTabBase } from './editor-tab-base'

export interface EditorContent extends EditorTabBase {
  type: 'editor'
  authority: DocumentRef['authority']
  isDirty: boolean
  hasExternalChange?: boolean
  unavailable?: DocumentUnavailable
  isVirtual: boolean
  language?: string
  languageOverride?: string
}
