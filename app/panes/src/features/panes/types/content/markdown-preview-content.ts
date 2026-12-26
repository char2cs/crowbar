import type { DocumentRef } from '@/lib/api/document/documents'
import type { EditorTabBase } from '../editor/editor-tab-base'

export interface MarkdownPreviewContent extends EditorTabBase {
  type: 'markdownPreview'
  content: string
  source: DocumentRef
}
