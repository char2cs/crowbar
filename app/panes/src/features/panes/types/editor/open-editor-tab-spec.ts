import type { DocumentRef } from '@/lib/api/document/documents'
import type { ExtensionPageSpec } from '@/features/extension-page/content/extension-page-spec'

export type OpenEditorTabSpec =
  | {
      type: 'editor'
      doc: DocumentRef
      name: string
      isVirtual?: boolean
      isPreview?: boolean
      language?: string
    }
  | {
      type: 'terminal'
      name?: string
      command?: string
      workingDirectory?: string
      sessionId?: string
      path?: string
      workspaceId: string
    }
  | { type: 'markdownPreview' | 'htmlPreview'; source: DocumentRef; name: string; content: string }
  | {
      type: 'browser'
      url?: string
      workspaceId: string
    }
  | { type: 'newTabPage'; workspaceId: string }
  | ExtensionPageSpec
