import type { DocumentRef } from '@/lib/api/document/documents'
import type { EditorTabBase } from '../editor/editor-tab-base'

export interface HtmlPreviewContent extends EditorTabBase {
  type: 'htmlPreview'
  content: string
  source: DocumentRef
}
